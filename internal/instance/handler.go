package instance

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"crysnal/internal/core"
	"crysnal/internal/fetch"
	"crysnal/internal/java"
)

// Handler 暴露实例相关的 HTTP 接口。
type Handler struct {
	store *Store
	// now 便于测试注入固定时间
	now func() time.Time
	// downloadCore / downloadJava 在测试中替换掉，避免单测真的去下载几百 MB
	downloadCore func(ctx context.Context, t core.Type, mcVersion, dest string) error
	downloadJava func(ctx context.Context, major string) (string, error)

	// 下载进度按客户端生成的 ID 存放，供创建期间轮询。
	progressMu sync.Mutex
	progress   map[string]*downloadProgress
}

// NewHandler 创建实例接口处理器。
func NewHandler(store *Store) *Handler {
	return &Handler{
		store:        store,
		now:          time.Now,
		downloadCore: core.Download,
		downloadJava: java.Download,
		progress:     make(map[string]*downloadProgress),
	}
}

// Create 处理 POST /api/instances：校验表单、生成实例并写入 panel.sqlite。
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("请求体解析失败: %v", err))
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	progressID := strings.TrimSpace(r.Header.Get("X-Download-Id"))
	if progressID != "" && !validProgressID(progressID) {
		writeError(w, http.StatusBadRequest, "下载进度标识不合法")
		return
	}
	ctx := r.Context()
	// PublicID 先于目录生成：默认实例目录是 instances/<PublicID>。
	publicID := newPublicID()
	// 先把选择解析成结果：目录 → 核心 jar → Java 可执行文件
	dir := strings.TrimSpace(req.Dir)
	if dir == "" {
		var err error
		if dir, err = defaultInstanceDir(publicID); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	serverCore, err := resolveCore(req.Core, dir)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	runJava, err := resolveJava(ctx, req.Java)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// 重名尽早挡掉，避免下载完几百 MB 才拿到 409
	taken, err := h.store.HasName(ctx, req.Name)
	if err != nil {
		slog.Error("读取实例列表失败", "err", err)
		writeError(w, http.StatusInternalServerError, "读取实例列表失败")
		return
	}
	if taken {
		writeError(w, http.StatusConflict, ErrDuplicateName.Error())
		return
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		slog.Error("创建实例目录失败", "dir", dir, "err", err)
		writeError(w, http.StatusInternalServerError, "创建实例目录失败: "+err.Error())
		return
	}

	// jar 路径相对实例目录落库；本地核心在目录外时会是 .. 开头的相对路径。
	relJar, err := filepath.Rel(dir, serverCore.JarPath)
	if err != nil {
		slog.Error("解析核心相对路径失败", "dir", dir, "jar", serverCore.JarPath, "err", err)
		writeError(w, http.StatusInternalServerError, "解析核心相对路径失败: "+err.Error())
		return
	}
	edition := "java"
	inst := Instance{
		PublicID:    publicID,
		Name:        req.Name,
		Status:      StatusInstalling,
		Edition:     &edition,
		Version:     serverCore.MCVersion,
		JarPath:     relJar,
		JavaBin:     runJava.Path,
		JavaArgs:    strings.TrimSpace(req.JVM.ExtraArgs),
		GamePort:    DefaultGamePort,
		InstanceDir: dir,
		AutoStart:   false,
		CreatedAt:   h.now().UTC(),
		CoreType:    serverCore.Type,
		MemoryMinMb: req.Memory.MinMb,
		MemoryMaxMb: req.Memory.MaxMb,
	}
	// 先插入 installing 占位行：创建期间就能在列表里看到，失败则删掉。
	if err := h.store.Create(ctx, &inst); err != nil {
		if errors.Is(err, ErrDuplicateName) {
			writeError(w, http.StatusConflict, err.Error())
			return
		}
		slog.Error("写入实例记录失败", "name", inst.Name, "err", err)
		writeError(w, http.StatusInternalServerError, "写入实例记录失败")
		return
	}
	// 下载失败或写库失败时清理占位行，避免留下 installing 僵尸实例。
	cleanup := func() {
		if err := h.store.Delete(context.WithoutCancel(ctx), inst.ID); err != nil {
			slog.Error("清理实例占位记录失败", "id", inst.ID, "err", err)
		}
	}

	if progressID != "" {
		h.beginProgress(progressID)
		// 任何没显式标记的退出路径都当作失败，避免前端一直转圈
		defer h.failProgressIfUnsettled(progressID, "创建已中断")
		ctx = fetch.WithProgress(ctx, func(done, total int64) {
			h.updateProgress(progressID, done, total)
		})
	}

	// 在线核心与面板下载的 Java 都在写库前落盘：创建成功即代表服务端能启动。
	if req.Core.Source != "local" {
		h.setProgressPhase(progressID, "下载服务端核心")
		slog.Info("开始下载服务端核心", "core", req.Core.CoreType, "mcVersion", req.Core.MCVersion, "dir", dir)
		if err := h.downloadCore(ctx, core.Type(req.Core.CoreType), req.Core.MCVersion, serverCore.JarPath); err != nil {
			msg := "下载服务端核心失败：" + err.Error()
			h.failProgress(progressID, msg)
			cleanup()
			status := http.StatusBadGateway
			if errors.Is(err, core.ErrUnknownCore) || errors.Is(err, core.ErrInvalidVersion) || errors.Is(err, core.ErrNotDownloadable) {
				status = http.StatusBadRequest
			}
			writeError(w, status, msg)
			return
		}
	}
	if req.Java.Source == "download" {
		h.setProgressPhase(progressID, "下载 Java "+req.Java.Version)
		slog.Info("开始下载 Java", "version", req.Java.Version)
		if _, err := h.downloadJava(ctx, req.Java.Version); err != nil {
			msg := "下载 Java 失败：" + err.Error()
			h.failProgress(progressID, msg)
			cleanup()
			writeError(w, http.StatusBadGateway, msg)
			return
		}
	}
	h.setProgressPhase(progressID, "写入实例记录")
	if err := h.store.UpdateStatus(ctx, inst.ID, StatusStopped); err != nil {
		msg := "更新实例状态失败"
		h.failProgress(progressID, msg)
		cleanup()
		slog.Error(msg, "id", inst.ID, "err", err)
		writeError(w, http.StatusInternalServerError, msg)
		return
	}
	inst.Status = StatusStopped
	inst.UpdatedAt = h.now().UTC()

	h.completeProgress(progressID)
	slog.Info("实例已创建", "id", inst.ID, "publicID", inst.PublicID, "name", inst.Name, "dir", inst.InstanceDir, "db", h.store.Path())
	writeJSON(w, http.StatusCreated, inst)
}

// List 处理 GET /api/instances。
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.List(r.Context())
	if err != nil {
		slog.Error("读取实例列表失败", "err", err)
		writeError(w, http.StatusInternalServerError, "读取实例列表失败")
		return
	}
	if items == nil {
		items = []Instance{}
	}
	writeJSON(w, http.StatusOK, items)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("写出响应失败", "err", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

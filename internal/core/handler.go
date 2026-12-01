package core

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
)

// Handler 提供 /api/cores/* 接口。
type Handler struct{}

// NewHandler 创建核心接口处理器。
func NewHandler() *Handler { return &Handler{} }

// Versions 处理 GET /api/cores/versions?type=paper：
// 返回该核心可选的 Minecraft 版本（新 → 旧）以及是否支持直接下载。
func (h *Handler) Versions(w http.ResponseWriter, r *http.Request) {
	raw := strings.TrimSpace(r.URL.Query().Get("type"))
	t := Type(raw)

	versions, err := Versions(r.Context(), t)
	if err != nil {
		if errors.Is(err, ErrUnknownCore) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		slog.Error("获取核心版本列表失败", "type", raw, "err", err)
		writeError(w, http.StatusBadGateway, "获取版本列表失败："+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"type":         t,
		"versions":     versions,
		"downloadable": t.Downloadable(),
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

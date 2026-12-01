package java

import (
	"encoding/json"
	"net/http"
)

// Handler 提供 /api/java/* 接口。
type Handler struct{}

func NewHandler() *Handler { return &Handler{} }

// List 处理 GET /api/java/list：返回环境中可用的 Java 列表。
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"items": Detect(r.Context())})
}

type validateRequest struct {
	Path string `json:"path"`
}

// Validate 处理 POST /api/java/validate：校验自定义路径是否是可用的 java 可执行文件。
func (h *Handler) Validate(w http.ResponseWriter, r *http.Request) {
	var req validateRequest
	if r.Body != nil && r.ContentLength != 0 {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "请求体不是合法 JSON")
			return
		}
	}

	info, err := CheckPath(r.Context(), req.Path)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, info)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

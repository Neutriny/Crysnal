package system

import (
	"encoding/json"
	"net/http"
	"runtime"
)

// Handler 提供 /api/system/* 接口。
type Handler struct{}

func NewHandler() *Handler { return &Handler{} }

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// Info 返回宿主机的硬件信息，前端用它给出内存建议值。
func (h *Handler) Info(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"totalMemMb": TotalMemoryMB(),
		"os":         runtime.GOOS,
		"arch":       runtime.GOARCH,
	})
}

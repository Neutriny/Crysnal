package instance

import (
	"net/http"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	// progressTTL 是完成/失败后的进度保留时间，供前端收尾轮询。
	progressTTL = time.Minute
	// maxProgressEntries 限制内存中的进度条数，防止异常客户端刷爆 map。
	maxProgressEntries = 64
	// 低于该速度且已下载一段时间判定为「太慢」，前端显示 warning。
	slowSpeed = 100 << 10
	slowAfter = 5 * time.Second
	// 超过该时间没有任何进度回调，判定为卡住。
	stallAfter = 8 * time.Second
)

var progressIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{8,64}$`)

// downloadProgress 是单个创建请求的下载进度，按客户端生成的 ID 存放在 Handler 内。
type downloadProgress struct {
	mu       sync.Mutex
	phase    string
	done     int64
	total    int64
	started  time.Time
	lastAt   time.Time
	finished bool
	failed   string
}

// progressSnapshot 是 GET /api/downloads/progress 的响应体。
type progressSnapshot struct {
	Found      bool    `json:"found"`
	Phase      string  `json:"phase"`
	Percent    float64 `json:"percent"`
	BytesDone  int64   `json:"bytesDone"`
	BytesTotal int64   `json:"bytesTotal"`
	Speed      float64 `json:"speed"`
	Slow       bool    `json:"slow"`
	Finished   bool    `json:"finished"`
	Error      string  `json:"error,omitempty"`
}

func validProgressID(id string) bool {
	return progressIDPattern.MatchString(id)
}

// Progress 处理 GET /api/downloads/progress?id=...：返回当前下载进度。
func (h *Handler) Progress(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	if !validProgressID(id) {
		writeError(w, http.StatusBadRequest, "下载进度标识不合法")
		return
	}
	p := h.progressEntry(id)
	if p == nil {
		// 请求可能还没进入下载阶段，前端把 found=false 当作准备中。
		writeJSON(w, http.StatusOK, progressSnapshot{})
		return
	}
	writeJSON(w, http.StatusOK, p.snapshot())
}

func (h *Handler) progressEntry(id string) *downloadProgress {
	h.progressMu.Lock()
	defer h.progressMu.Unlock()
	return h.progress[id]
}

func (h *Handler) beginProgress(id string) {
	now := time.Now()
	h.progressMu.Lock()
	defer h.progressMu.Unlock()
	if h.progress == nil {
		h.progress = make(map[string]*downloadProgress)
	}
	h.pruneProgressLocked(now)
	h.progress[id] = &downloadProgress{phase: "准备实例", started: now, lastAt: now}
}

// pruneProgressLocked 清理过期的完成记录；仍超限时淘汰最久未活动的一半。
func (h *Handler) pruneProgressLocked(now time.Time) {
	for id, p := range h.progress {
		p.mu.Lock()
		settled := p.finished || p.failed != ""
		stale := now.Sub(p.lastAt) > progressTTL
		p.mu.Unlock()
		if settled && stale {
			delete(h.progress, id)
		}
	}
	if len(h.progress) < maxProgressEntries {
		return
	}
	ids := make([]string, 0, len(h.progress))
	last := make(map[string]time.Time, len(h.progress))
	for id, p := range h.progress {
		p.mu.Lock()
		last[id] = p.lastAt
		p.mu.Unlock()
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return last[ids[i]].Before(last[ids[j]]) })
	for _, id := range ids[:len(ids)/2] {
		delete(h.progress, id)
	}
}

// setProgressPhase 切换到新的下载阶段并重置字节计数。
func (h *Handler) setProgressPhase(id, phase string) {
	if id == "" {
		return
	}
	p := h.progressEntry(id)
	if p == nil {
		return
	}
	now := time.Now()
	p.mu.Lock()
	p.phase = phase
	p.done = 0
	p.total = 0
	p.started = now
	p.lastAt = now
	p.mu.Unlock()
}

func (h *Handler) updateProgress(id string, done, total int64) {
	if id == "" {
		return
	}
	p := h.progressEntry(id)
	if p == nil {
		return
	}
	p.mu.Lock()
	if done >= p.done {
		p.done = done
	}
	if total > 0 {
		p.total = total
	}
	p.lastAt = time.Now()
	p.mu.Unlock()
}

func (h *Handler) completeProgress(id string) {
	if id == "" {
		return
	}
	p := h.progressEntry(id)
	if p == nil {
		return
	}
	p.mu.Lock()
	p.finished = true
	if p.total > 0 && p.done < p.total {
		p.done = p.total
	}
	p.lastAt = time.Now()
	p.mu.Unlock()
}

func (h *Handler) failProgress(id, msg string) {
	if id == "" {
		return
	}
	p := h.progressEntry(id)
	if p == nil {
		return
	}
	p.mu.Lock()
	p.failed = msg
	p.finished = true
	p.lastAt = time.Now()
	p.mu.Unlock()
}

// failProgressIfUnsettled 作为兜底：创建流程异常退出但没显式标记时补一个失败状态。
func (h *Handler) failProgressIfUnsettled(id, msg string) {
	p := h.progressEntry(id)
	if p == nil {
		return
	}
	p.mu.Lock()
	settled := p.finished || p.failed != ""
	p.mu.Unlock()
	if !settled {
		h.failProgress(id, msg)
	}
}

func (p *downloadProgress) snapshot() progressSnapshot {
	p.mu.Lock()
	defer p.mu.Unlock()

	now := time.Now()
	out := progressSnapshot{
		Found:      true,
		Phase:      p.phase,
		BytesDone:  p.done,
		BytesTotal: p.total,
		Finished:   p.finished,
		Error:      p.failed,
	}
	switch {
	case p.total > 0:
		out.Percent = float64(p.done) / float64(p.total) * 100
		if out.Percent > 100 {
			out.Percent = 100
		}
	case p.finished:
		out.Percent = 100
	}

	elapsed := now.Sub(p.started).Seconds()
	if elapsed > 0 && p.done > 0 {
		out.Speed = float64(p.done) / elapsed
	}
	downloading := !p.finished && p.failed == "" && (p.total <= 0 || p.done < p.total)
	if downloading {
		if now.Sub(p.lastAt) > stallAfter {
			out.Slow = true
		}
		if elapsed >= slowAfter.Seconds() && out.Speed > 0 && out.Speed < slowSpeed {
			out.Slow = true
		}
	}
	return out
}

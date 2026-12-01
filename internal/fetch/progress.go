package fetch

import (
	"context"
	"io"
	"time"
)

// ProgressFunc 接收下载进度：已写入字节数与总字节数（总数为 0 表示未知）。
type ProgressFunc func(done, total int64)

type progressKey struct{}

// WithProgress 返回携带进度回调的 context，File 在写入过程中会定期回调。
func WithProgress(ctx context.Context, fn ProgressFunc) context.Context {
	if fn == nil {
		return ctx
	}
	return context.WithValue(ctx, progressKey{}, fn)
}

// reportProgress 调用 context 中的回调；没有回调时什么也不做。
func reportProgress(ctx context.Context, done, total int64) {
	if fn, ok := ctx.Value(progressKey{}).(ProgressFunc); ok {
		fn(done, total)
	}
}

// progressWriter 在写文件的同时上报进度。最多每 200ms 上报一次，
// 避免大文件逐块回调把锁打得太频繁，轮询端也看不出差别。
type progressWriter struct {
	ctx        context.Context
	dst        io.Writer
	total      int64
	done       int64
	lastReport time.Time
}

func (w *progressWriter) Write(p []byte) (int, error) {
	n, err := w.dst.Write(p)
	w.done += int64(n)
	w.report(false)
	return n, err
}

func (w *progressWriter) report(force bool) {
	now := time.Now()
	if !force && w.done != w.total && now.Sub(w.lastReport) < 200*time.Millisecond {
		return
	}
	w.lastReport = now
	reportProgress(w.ctx, w.done, w.total)
}

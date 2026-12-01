// Package fetch 提供面板下载服务端核心与 Java 时共用的 HTTP 工具：
// 统一的 User-Agent、超时策略，以及边下载边校验的 File。
package fetch

import (
	"context"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

// UserAgent 是访问下载源时使用的标识。Paper 等源会拒绝没有 UA 的请求。
const UserAgent = "Crysnal/0.2 (Minecraft server panel)"

// Client 是所有下载共用的 HTTP 客户端。
// 不设总超时：大文件耗时取决于网速，交由调用方的 context 取消；
// 这里只限制建连、TLS 握手与等待响应头的时间，避免源站无响应时一直挂着。
var Client = &http.Client{
	Transport: &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           (&net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		TLSHandshakeTimeout:   15 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
		IdleConnTimeout:       90 * time.Second,
		ForceAttemptHTTP2:     true,
	},
}

// JSON 请求 url 并把 JSON 响应解析到 v。
func JSON(ctx context.Context, url string, v any) error {
	resp, err := get(ctx, url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// 版本清单/构建信息都在几百 KB 内，限制上限防止源站异常返回巨型响应
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(v); err != nil {
		return fmt.Errorf("解析 %s 的响应: %w", url, err)
	}
	return nil
}

// Bytes 请求 url 并返回响应体，用于没有 JSON 接口的目录索引页面。
func Bytes(ctx context.Context, url string) ([]byte, error) {
	resp, err := get(ctx, url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("读取 %s 的响应: %w", url, err)
	}
	return body, nil
}

// Checksums 描述期望的文件校验值，空字段跳过对应校验。
type Checksums struct {
	SHA1   string
	SHA256 string
	MD5    string
	// Size 大于 0 时校验下载到的字节数
	Size int64
}

// File 下载 url 到 dest，并在写入过程中同步计算校验值。
// dest 由调用方决定（通常是 .part 临时文件），失败时由调用方清理。
func File(ctx context.Context, url, dest string, want Checksums) error {
	resp, err := get(ctx, url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	f, err := os.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return fmt.Errorf("创建下载文件: %w", err)
	}
	defer f.Close()

	writers := []io.Writer{f}
	var (
		sha1Hash   hash.Hash
		sha256Hash hash.Hash
		md5Hash    hash.Hash
	)
	if want.SHA1 != "" {
		sha1Hash = sha1.New()
		writers = append(writers, sha1Hash)
	}
	if want.SHA256 != "" {
		sha256Hash = sha256.New()
		writers = append(writers, sha256Hash)
	}
	if want.MD5 != "" {
		md5Hash = md5.New()
		writers = append(writers, md5Hash)
	}

	total := want.Size
	if total <= 0 {
		total = resp.ContentLength
	}
	progress := &progressWriter{ctx: ctx, dst: io.MultiWriter(writers...), total: total}
	n, err := io.Copy(progress, resp.Body)
	if err != nil {
		return fmt.Errorf("下载 %s: %w", url, err)
	}
	progress.report(true)
	if err := f.Sync(); err != nil {
		return fmt.Errorf("写入下载文件: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("关闭下载文件: %w", err)
	}

	if want.Size > 0 && n != want.Size {
		return fmt.Errorf("文件大小不符：期望 %d 字节，实际 %d 字节", want.Size, n)
	}
	if sha1Hash != nil {
		if err := checkHash("SHA-1", sha1Hash, want.SHA1); err != nil {
			return err
		}
	}
	if sha256Hash != nil {
		if err := checkHash("SHA-256", sha256Hash, want.SHA256); err != nil {
			return err
		}
	}
	if md5Hash != nil {
		if err := checkHash("MD5", md5Hash, want.MD5); err != nil {
			return err
		}
	}
	return nil
}

func checkHash(algo string, h hash.Hash, want string) error {
	got := hex.EncodeToString(h.Sum(nil))
	if !strings.EqualFold(got, strings.TrimSpace(want)) {
		return fmt.Errorf("%s 校验失败：期望 %s，实际 %s", algo, want, got)
	}
	return nil
}

func get(ctx context.Context, rawURL string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, fmt.Errorf("构造请求: %w", err)
	}
	req.Header.Set("User-Agent", UserAgent)

	resp, err := Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求 %s: %w", rawURL, err)
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		_ = resp.Body.Close()
		return nil, fmt.Errorf("请求 %s 返回 %s: %s", rawURL, resp.Status, snippet(string(body)))
	}
	return resp, nil
}

// snippet 截断异常响应体，避免把整页 HTML 塞进错误信息。
func snippet(s string) string {
	s = strings.TrimSpace(strings.Join(strings.Fields(s), " "))
	const max = 200
	if len(s) > max {
		s = s[:max] + "…"
	}
	if s == "" {
		return "(空响应)"
	}
	return s
}

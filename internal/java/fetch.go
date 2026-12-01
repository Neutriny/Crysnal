package java

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"crysnal/internal/fetch"
)

// 元数据取自 Adoptium 官方 API，安装包依次尝试兰州大学、清华 TUNA 镜像：
//
//	https://mirror.lzu.edu.cn/adoptium/<major>/jdk/<arch>/<os>/<asset>
//	https://mirrors.tuna.tsinghua.edu.cn/Adoptium/<major>/jdk/<arch>/<os>/<asset>
//
// 镜像目录按主版本/架构/系统细分，通常只保留当前版本的 msi 与 zip（Linux 为 tar.gz），
// 直接用 Adoptium 给出的文件名拼接即可；镜像不可用时回退 GitHub 原始下载链接。
const (
	adoptiumLatestURL = "https://api.adoptium.net/v3/assets/latest/%s/hotspot?os=%s&architecture=%s&image_type=jdk"
	lzuHost           = "mirror.lzu.edu.cn"
	lzuPathPrefix     = "/adoptium/"
	tunaHost          = "mirrors.tuna.tsinghua.edu.cn"
	tunaPathPrefix    = "/Adoptium/"
)

// adoptiumRelease 对应 GET /v3/assets/latest 返回数组里的一项。
type adoptiumRelease struct {
	Binary struct {
		Package struct {
			Name     string `json:"name"`
			Link     string `json:"link"`
			Size     int64  `json:"size"`
			Checksum string `json:"checksum"`
		} `json:"package"`
	} `json:"binary"`
}

// javaAsset 是挑选出来的安装包。
type javaAsset struct {
	Name     string
	Link     string
	Size     int64
	Checksum string
}

// majorLocks 保证同一主版本同时只下载一次（多个实例并发创建时共用一份 JDK）。
var majorLocks sync.Map

func lockMajor(major string) *sync.Mutex {
	value, _ := majorLocks.LoadOrStore(major, &sync.Mutex{})
	return value.(*sync.Mutex)
}

// Download 下载并安装指定主版本的 Temurin JDK，返回 java 可执行文件路径。
// 已经安装过的版本直接复用。
func Download(ctx context.Context, major string) (string, error) {
	if _, err := InstallDir(major); err != nil {
		return "", err
	}
	if exe, ok := Installed(major); ok {
		return exe, nil
	}

	lock := lockMajor(major)
	lock.Lock()
	defer lock.Unlock()
	// 等锁期间可能已被另一个请求装好
	if exe, ok := Installed(major); ok {
		return exe, nil
	}

	item, err := latestAsset(ctx, major)
	if err != nil {
		return "", err
	}

	workDir, err := os.MkdirTemp("", "crysnal-java-"+major+"-")
	if err != nil {
		return "", fmt.Errorf("创建 Java 下载临时目录: %w", err)
	}
	defer func() {
		if err := os.RemoveAll(workDir); err != nil {
			slog.Warn("清理 Java 临时目录失败", "dir", workDir, "err", err)
		}
	}()

	archivePath := filepath.Join(workDir, filepath.Base(item.Name))
	sources := downloadSources(major, item)

	var lastErr error
	for _, source := range sources {
		slog.Info("下载 Java 安装包", "major", major, "url", source)
		err := fetch.File(ctx, source, archivePath, fetch.Checksums{SHA256: item.Checksum, Size: item.Size})
		if err == nil {
			lastErr = nil
			break
		}
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		lastErr = err
		slog.Warn("Java 下载源不可用，尝试下一个", "url", source, "err", err)
		_ = os.Remove(archivePath)
	}
	if lastErr != nil {
		return "", fmt.Errorf("下载 Java %s 安装包: %w", major, lastErr)
	}

	extractDir := filepath.Join(workDir, "extract")
	if err := extractArchive(archivePath, extractDir); err != nil {
		return "", fmt.Errorf("解压 Java %s 安装包: %w", major, err)
	}

	exe, err := Install(major, extractDir)
	if err != nil {
		return "", err
	}
	if _, err := ValidateInstalled(ctx, major); err != nil {
		return "", fmt.Errorf("Java %s 安装后无法运行: %w", major, err)
	}
	return exe, nil
}

func latestAsset(ctx context.Context, major string) (javaAsset, error) {
	osName, err := adoptiumOS()
	if err != nil {
		return javaAsset{}, err
	}
	arch, err := adoptiumArch()
	if err != nil {
		return javaAsset{}, err
	}

	var releases []adoptiumRelease
	endpoint := fmt.Sprintf(adoptiumLatestURL, major, osName, arch)
	if err := fetch.JSON(ctx, endpoint, &releases); err != nil {
		return javaAsset{}, fmt.Errorf("查询 Adoptium Java %s: %w", major, err)
	}

	for _, release := range releases {
		pkg := release.Binary.Package
		if pkg.Link == "" || !isArchive(pkg.Name) {
			continue
		}
		return javaAsset{
			Name:     pkg.Name,
			Link:     pkg.Link,
			Size:     pkg.Size,
			Checksum: pkg.Checksum,
		}, nil
	}
	return javaAsset{}, fmt.Errorf("Adoptium 没有适用于当前系统（%s/%s）的 Java %s 安装包", osName, arch, major)
}

func adoptiumOS() (string, error) {
	switch runtime.GOOS {
	case "windows", "linux":
		return runtime.GOOS, nil
	case "darwin":
		return "mac", nil
	default:
		return "", fmt.Errorf("暂不支持在 %s 上下载 Java", runtime.GOOS)
	}
}

func adoptiumArch() (string, error) {
	switch runtime.GOARCH {
	case "amd64":
		return "x64", nil
	case "arm64":
		return "aarch64", nil
	case "386":
		return "x86", nil
	default:
		return "", fmt.Errorf("暂不支持在 %s 架构上下载 Java", runtime.GOARCH)
	}
}

func isArchive(name string) bool {
	lower := strings.ToLower(name)
	return strings.HasSuffix(lower, ".zip") ||
		strings.HasSuffix(lower, ".tar.gz") ||
		strings.HasSuffix(lower, ".tgz")
}

// mirrorURL 拼出镜像站上的安装包地址。
func mirrorURL(host, prefix, major, name string) (string, error) {
	osName, err := adoptiumOS()
	if err != nil {
		return "", err
	}
	arch, err := adoptiumArch()
	if err != nil {
		return "", err
	}
	u := url.URL{
		Scheme: "https",
		Host:   host,
		Path:   fmt.Sprintf("%s%s/jdk/%s/%s/%s", prefix, major, arch, osName, name),
	}
	return u.String(), nil
}

// downloadSources 按优先级列出安装包下载地址：兰州大学 → 清华 TUNA → GitHub。
func downloadSources(major string, item javaAsset) []string {
	sources := make([]string, 0, 3)
	for _, mirror := range []struct{ host, prefix string }{
		{lzuHost, lzuPathPrefix},
		{tunaHost, tunaPathPrefix},
	} {
		u, err := mirrorURL(mirror.host, mirror.prefix, major, item.Name)
		if err != nil {
			slog.Warn("无法拼接镜像地址，跳过", "host", mirror.host, "asset", item.Name, "err", err)
			continue
		}
		sources = append(sources, u)
	}
	return append(sources, item.Link)
}

func extractArchive(archivePath, dest string) error {
	lower := strings.ToLower(archivePath)
	switch {
	case strings.HasSuffix(lower, ".zip"):
		return extractZip(archivePath, dest)
	case strings.HasSuffix(lower, ".tar.gz"), strings.HasSuffix(lower, ".tgz"):
		return extractTarGz(archivePath, dest)
	default:
		return fmt.Errorf("不支持的压缩格式: %s", filepath.Base(archivePath))
	}
}

func extractZip(archivePath, dest string) error {
	r, err := zip.OpenReader(archivePath)
	if err != nil {
		return err
	}
	defer r.Close()

	for _, f := range r.File {
		target, err := safeJoin(dest, f.Name)
		if err != nil {
			return err
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		mode := f.Mode().Perm()
		if mode == 0 {
			mode = 0o644
		}
		rc, err := f.Open()
		if err != nil {
			return fmt.Errorf("读取压缩包内 %s: %w", f.Name, err)
		}
		err = writeFile(target, rc, mode)
		_ = rc.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func extractTarGz(archivePath, dest string) error {
	f, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer f.Close()

	gz, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("读取 gzip: %w", err)
	}
	defer gz.Close()

	tr := tar.NewReader(gz)
	for {
		header, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}

		target, err := safeJoin(dest, header.Name)
		if err != nil {
			return err
		}
		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			mode := os.FileMode(header.Mode).Perm()
			if mode == 0 {
				mode = 0o644
			}
			if err := writeFile(target, tr, mode); err != nil {
				return err
			}
		case tar.TypeSymlink:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			if err := validateLink(dest, target, header.Linkname); err != nil {
				return err
			}
			_ = os.Remove(target)
			if err := os.Symlink(header.Linkname, target); err != nil {
				return fmt.Errorf("创建符号链接 %s: %w", header.Name, err)
			}
		case tar.TypeLink:
			linkTarget, err := safeJoin(dest, header.Linkname)
			if err != nil {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			_ = os.Remove(target)
			if err := os.Link(linkTarget, target); err != nil {
				return fmt.Errorf("创建硬链接 %s: %w", header.Name, err)
			}
		default:
			// PAX 头、设备文件等一律忽略
		}
	}
}

func writeFile(target string, r io.Reader, mode os.FileMode) error {
	f, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, r); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

// safeJoin 把压缩包内的相对路径拼到 base 下，拒绝绝对路径与目录穿越。
func safeJoin(base, name string) (string, error) {
	clean := filepath.Clean(filepath.FromSlash(name))
	if clean == "." {
		return base, nil
	}
	if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("压缩包包含非法路径 %q", name)
	}

	target := filepath.Join(base, clean)
	rel, err := filepath.Rel(base, target)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("压缩包包含非法路径 %q", name)
	}
	return target, nil
}

// validateLink 确认符号链接解析后仍落在解压目录内。
func validateLink(base, linkPath, linkname string) error {
	if filepath.IsAbs(linkname) {
		return fmt.Errorf("压缩包包含绝对符号链接 %q", linkname)
	}
	resolved := filepath.Join(filepath.Dir(linkPath), filepath.FromSlash(linkname))
	rel, err := filepath.Rel(base, resolved)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return fmt.Errorf("压缩包包含指向外部的符号链接 %q", linkname)
	}
	return nil
}

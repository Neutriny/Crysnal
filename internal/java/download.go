package java

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"crysnal/internal/storage"
)

// 面板下载的 Java 按主版本号共享存放：CrysnalData/JDK/<major>/bin/java(.exe)。
// 多个实例共用同一份，升级一次全部生效；数据库里记录解析后的绝对路径，
// 因此以后调整目录布局只需更新库里该字段，不影响已创建的实例。

// InstallDir 返回某个主版本 Java 的安装目录（绝对路径）。
func InstallDir(major string) (string, error) {
	if !isMajor(major) {
		return "", fmt.Errorf("非法的 Java 主版本号 %q", major)
	}
	dir := filepath.Join(storage.JDKDir(), major)
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("解析 Java 安装目录: %w", err)
	}
	return abs, nil
}

// InstallPath 返回安装目录下 java 可执行文件的绝对路径。
func InstallPath(major string) (string, error) {
	dir, err := InstallDir(major)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "bin", exeName()), nil
}

// Installed 返回 java 可执行文件路径，以及它是否已经就位。
func Installed(major string) (path string, ok bool) {
	path, err := InstallPath(major)
	if err != nil {
		return "", false
	}
	info, err := os.Stat(path)
	return path, err == nil && !info.IsDir()
}

// Install 把解压好的 JDK 归位到 InstallDir(major)：
// 剥掉压缩包自带的单一顶层目录（如 jdk-21.0.5+11/），保证最终路径固定为
// <dir>/bin/java.exe，调用方无需再做模糊匹配。同主版本的旧目录会被整体替换。
func Install(major, extractedDir string) (string, error) {
	root, err := findJDKRoot(extractedDir)
	if err != nil {
		return "", err
	}
	target, err := InstallDir(major)
	if err != nil {
		return "", err
	}
	if err := os.RemoveAll(target); err != nil {
		return "", fmt.Errorf("清理旧的 Java 目录: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return "", fmt.Errorf("创建 Java 目录: %w", err)
	}
	if err := moveTree(root, target); err != nil {
		return "", err
	}

	exe, err := InstallPath(major)
	if err != nil {
		return "", err
	}
	// 归位后再确认一次：安装半途失败时清掉残留目录，避免留下半个 JDK
	if info, serr := os.Stat(exe); serr != nil || info.IsDir() {
		if rerr := os.RemoveAll(target); rerr != nil {
			slog.Warn("清理残留的 Java 目录失败", "dir", target, "err", rerr)
		}
		return "", fmt.Errorf("安装包内缺少 %s，请检查下载文件", filepath.Join("bin", exeName()))
	}
	return exe, nil
}

// ValidateInstalled 运行安装好的 java -version，确认能执行且主版本号一致。
func ValidateInstalled(ctx context.Context, major string) (Info, error) {
	exe, err := InstallPath(major)
	if err != nil {
		return Info{}, err
	}
	info, err := CheckPath(ctx, exe)
	if err != nil {
		return Info{}, err
	}
	if got := MajorOf(info.Version); got != major {
		return Info{}, fmt.Errorf("Java 主版本不符：期望 %s，实际 %s", major, info.Version)
	}
	return info, nil
}

// MajorOf 从版本串取主版本号：25.0.5 → 25，1.8.0_442 → 8。
func MajorOf(version string) string {
	v := strings.TrimSpace(version)
	v = strings.TrimPrefix(v, "1.")
	if i := strings.IndexAny(v, "._-+"); i >= 0 {
		v = v[:i]
	}
	return v
}

// isMajor 判断是否为纯数字主版本号，防止 "21/../../etc" 这类路径穿越。
func isMajor(major string) bool {
	if major == "" || strings.TrimSpace(major) != major {
		return false
	}
	_, err := strconv.Atoi(major)
	return err == nil
}

// hasJavaBin 判断 dir 是否是一个 JDK 根目录（含 bin/java）。
func hasJavaBin(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, "bin", exeName()))
	return err == nil && !info.IsDir()
}

// findJDKRoot 接受「JDK 根目录」或「解压目录」，返回真正含 bin/java 的那一层。
// 依次向下钻时要求每层只含一个子目录，避免在多发行版混合解压时猜错。
func findJDKRoot(dir string) (string, error) {
	dir = filepath.Clean(dir)
	for depth := 0; depth < 3; depth++ {
		if hasJavaBin(dir) {
			return dir, nil
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return "", fmt.Errorf("读取解压目录: %w", err)
		}
		var only string
		dirs := 0
		for _, entry := range entries {
			if entry.IsDir() {
				dirs++
				only = filepath.Join(dir, entry.Name())
			}
		}
		if dirs != 1 {
			break
		}
		dir = only
	}
	return "", errors.New("解压目录中未找到 " + filepath.Join("bin", exeName()))
}

// moveTree 优先用 Rename（同盘瞬间完成），跨盘时退回复制后删除。
func moveTree(src, dst string) error {
	if err := os.Rename(src, dst); err == nil {
		return nil
	}
	if err := copyTree(src, dst); err != nil {
		_ = os.RemoveAll(dst)
		return err
	}
	if err := os.RemoveAll(src); err != nil {
		slog.Warn("清理解压临时目录失败", "dir", src, "err", err)
	}
	return nil
}

// copyTree 递归复制目录，保留文件权限。
func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if err := copyFile(path, target, info.Mode()); err != nil {
			return fmt.Errorf("复制 %s: %w", rel, err)
		}
		return nil
	})
}

func copyFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode.Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

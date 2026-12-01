package instance

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"crysnal/internal/java"
	"crysnal/internal/storage"
)

// resolveCore 把核心来源解析成「启动时真正要用的 jar 路径」。
//
//   - local：使用用户选中的文件（必须是已存在的普通文件），核心类型与版本可能未知。
//   - online：固定落在 <实例目录>/server.jar，创建流程会在写库前
//     把选中的核心下载到该路径。
func resolveCore(req CoreRequest, dir string) (Core, error) {
	core := Core{Type: req.CoreType, MCVersion: req.MCVersion}
	switch req.Source {
	case "local":
		abs, err := filepath.Abs(strings.TrimSpace(req.LocalPath))
		if err != nil {
			return Core{}, fmt.Errorf("核心路径格式不正确: %s", req.LocalPath)
		}
		if !existsFile(abs) {
			return Core{}, fmt.Errorf("核心文件不可用: %s", abs)
		}
		core.JarPath = abs
		return core, nil
	case "online", "":
		core.JarPath = filepath.Join(dir, ServerJarName)
		return core, nil
	default:
		return Core{}, fmt.Errorf("未知的核心来源 %q", req.Source)
	}
}

// resolveJava 在创建实例时把 Java 来源解析成绝对路径，写入 Java.Path。
//
//   - download：面板内下载的 Java 固定在 CrysnalData/JDK/<主版本>/bin/java，
//     创建流程随后会调用 java.Download 把它装好。
//   - detected / custom：路径必须仍然可用，否则拒绝创建，避免留下启动不了的实例。
func resolveJava(ctx context.Context, req JavaRequest) (Java, error) {
	switch req.Source {
	case "download":
		path, err := java.InstallPath(req.Version)
		if err != nil {
			return Java{}, err
		}
		return Java{Path: path}, nil
	case "detected", "custom":
		raw := req.DetectedPath
		if req.Source == "custom" {
			raw = req.CustomPath
		}
		abs, err := filepath.Abs(strings.TrimSpace(raw))
		if err != nil {
			return Java{}, fmt.Errorf("Java 路径格式不正确: %s", raw)
		}
		if !existsFile(abs) {
			return Java{}, fmt.Errorf("Java 路径不可用: %s", abs)
		}
		return Java{Path: abs}, nil
	default:
		return Java{}, fmt.Errorf("未知的 Java 来源 %q", req.Source)
	}
}

// existsFile 判断路径存在且是普通文件。
func existsFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// defaultInstanceDir 返回实例的默认目录：CrysnalData/instances/<PublicID>。
// 默认值由后端拼装并落成绝对路径，前端只负责展示提示。
func defaultInstanceDir(publicID string) (string, error) {
	abs, err := filepath.Abs(filepath.Join(storage.InstancesDir(), publicID))
	if err != nil {
		return "", fmt.Errorf("解析实例目录: %w", err)
	}
	return abs, nil
}

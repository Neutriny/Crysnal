// Package core 获取 Minecraft 服务端核心的可用版本，并把选中的核心下载到实例目录。
//
// 各核心的元数据都取自官方源：
//   - Vanilla：piston-meta 版本清单
//   - Paper：Fill v3 API
//   - Purpur：PurpurMC v2 API
//   - Spigot：官网只提供版本索引，不提供成品 jar（需 BuildTools 构建），
//     因此只支持列版本，下载会返回 ErrNotDownloadable。
package core

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// Type 是服务端核心类型，与前端 core.coreType 对应。
type Type string

const (
	Vanilla Type = "vanilla"
	Paper   Type = "paper"
	Purpur  Type = "purpur"
	Spigot  Type = "spigot"
)

var (
	// ErrUnknownCore 表示请求了不支持的核心类型。
	ErrUnknownCore = errors.New("未知的服务端核心")
	// ErrInvalidVersion 表示 Minecraft 版本号格式非法（防止拼进 URL 时注入）。
	ErrInvalidVersion = errors.New("非法的 Minecraft 版本号")
	// ErrNotDownloadable 表示该核心不提供成品服务端 jar。
	ErrNotDownloadable = errors.New("Spigot 官网只提供构建工具 BuildTools，不提供成品服务端 jar；请先本地构建，再用「选择本地文件」创建实例")
)

// Valid 报告核心类型是否受支持。
func (t Type) Valid() bool {
	switch t {
	case Vanilla, Paper, Purpur, Spigot:
		return true
	default:
		return false
	}
}

// Downloadable 报告该核心是否支持面板直接下载。
func (t Type) Downloadable() bool { return t.Valid() && t != Spigot }

// DisplayName 返回展示用名称。
func (t Type) DisplayName() string {
	switch t {
	case Vanilla:
		return "Vanilla"
	case Paper:
		return "Paper"
	case Purpur:
		return "Purpur"
	case Spigot:
		return "Spigot"
	default:
		return string(t)
	}
}

// releaseVersion 匹配正式版版本号（1.21.4、26.3、1.7.10），
// 用于过滤各 API 返回的 -pre / -rc 构建。
var releaseVersion = regexp.MustCompile(`^\d+(\.\d+)+$`)

// versionPattern 是允许出现在下载 URL 里的版本号字符集。
var versionPattern = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z._+-]{0,31}$`)

func validateVersion(v string) error {
	if !versionPattern.MatchString(v) {
		return fmt.Errorf("%w: %q", ErrInvalidVersion, v)
	}
	return nil
}

func isRelease(v string) bool { return releaseVersion.MatchString(v) }

// reverse 返回倒序副本，用于把 API 的「旧 → 新」变成界面习惯的「新 → 旧」。
func reverse(items []string) []string {
	out := make([]string, len(items))
	for i, v := range items {
		out[len(items)-1-i] = v
	}
	return out
}

// dedupe 去重并保持原顺序。
func dedupe(items []string) []string {
	seen := make(map[string]struct{}, len(items))
	out := make([]string, 0, len(items))
	for _, v := range items {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}

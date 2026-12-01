package core

import (
	"context"
	"fmt"
	"regexp"
	"sync"
	"time"

	"crysnal/internal/fetch"
)

const (
	vanillaManifestURL = "https://piston-meta.mojang.com/mc/game/version_manifest_v2.json"
	paperVersionsURL   = "https://fill.papermc.io/v3/projects/paper/versions"
	purpurVersionsURL  = "https://api.purpurmc.org/v2/purpur/"
	spigotVersionsURL  = "https://hub.spigotmc.org/versions/"
)

// versionsTTL 是版本清单的内存缓存时长。版本更新并不频繁，
// 缓存可以避免每次打开选择库都打一轮官方 API（也避开源站限流）。
const versionsTTL = 10 * time.Minute

type cachedVersions struct {
	at       time.Time
	versions []string
}

var (
	versionsMu    sync.Mutex
	versionsCache = map[Type]cachedVersions{}
)

// Versions 返回某核心可选的 Minecraft 版本，按新 → 旧排序。
// Spigot 返回的是官网版本索引（可用于 BuildTools），但它不是可下载的成品。
func Versions(ctx context.Context, t Type) ([]string, error) {
	if !t.Valid() {
		return nil, fmt.Errorf("%w: %q", ErrUnknownCore, t)
	}

	versionsMu.Lock()
	cached, ok := versionsCache[t]
	versionsMu.Unlock()
	if ok && time.Since(cached.at) < versionsTTL {
		return append([]string(nil), cached.versions...), nil
	}

	versions, err := fetchVersions(ctx, t)
	if err != nil {
		return nil, err
	}
	if len(versions) == 0 {
		return nil, fmt.Errorf("%s 未返回可用的 Minecraft 版本", t.DisplayName())
	}

	versionsMu.Lock()
	versionsCache[t] = cachedVersions{at: time.Now(), versions: versions}
	versionsMu.Unlock()
	return append([]string(nil), versions...), nil
}

func fetchVersions(ctx context.Context, t Type) ([]string, error) {
	switch t {
	case Vanilla:
		return vanillaVersions(ctx)
	case Paper:
		return paperVersions(ctx)
	case Purpur:
		return purpurVersions(ctx)
	case Spigot:
		return spigotVersions(ctx)
	default:
		return nil, fmt.Errorf("%w: %q", ErrUnknownCore, t)
	}
}

func vanillaVersions(ctx context.Context) ([]string, error) {
	var manifest struct {
		Versions []struct {
			ID   string `json:"id"`
			Type string `json:"type"`
		} `json:"versions"`
	}
	if err := fetch.JSON(ctx, vanillaManifestURL, &manifest); err != nil {
		return nil, fmt.Errorf("获取 Mojang 版本清单: %w", err)
	}

	out := make([]string, 0, len(manifest.Versions))
	for _, v := range manifest.Versions {
		// 界面只提供正式版；快照没有稳定的服务端 jar，避免用户踩坑
		if v.Type == "release" {
			out = append(out, v.ID)
		}
	}
	return dedupe(out), nil
}

func paperVersions(ctx context.Context) ([]string, error) {
	var resp struct {
		Versions []struct {
			Version struct {
				ID string `json:"id"`
			} `json:"version"`
		} `json:"versions"`
	}
	if err := fetch.JSON(ctx, paperVersionsURL, &resp); err != nil {
		return nil, fmt.Errorf("获取 Paper 版本列表: %w", err)
	}

	out := make([]string, 0, len(resp.Versions))
	for _, item := range resp.Versions {
		// 过滤 -pre / -rc，界面上只留正式版
		if isRelease(item.Version.ID) {
			out = append(out, item.Version.ID)
		}
	}
	return dedupe(out), nil
}

func purpurVersions(ctx context.Context) ([]string, error) {
	var resp struct {
		Versions []string `json:"versions"`
	}
	if err := fetch.JSON(ctx, purpurVersionsURL, &resp); err != nil {
		return nil, fmt.Errorf("获取 Purpur 版本列表: %w", err)
	}

	out := make([]string, 0, len(resp.Versions))
	for _, v := range resp.Versions {
		if isRelease(v) {
			out = append(out, v)
		}
	}
	// Purpur 返回旧 → 新，界面统一新 → 旧
	return reverse(dedupe(out)), nil
}

var spigotHref = regexp.MustCompile(`href="([^"]+)\.json"`)

func spigotVersions(ctx context.Context) ([]string, error) {
	page, err := fetch.Bytes(ctx, spigotVersionsURL)
	if err != nil {
		return nil, fmt.Errorf("获取 Spigot 版本索引: %w", err)
	}
	return parseSpigotVersions(page), nil
}

// parseSpigotVersions 从 Apache 目录索引里取出可构建的版本号。
// 索引按旧 → 新排列，这里翻转为新 → 旧；latest.json 不是版本，需跳过。
func parseSpigotVersions(page []byte) []string {
	matches := spigotHref.FindAllSubmatch(page, -1)
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		v := string(m[1])
		if v == "latest" || !isRelease(v) {
			continue
		}
		out = append(out, v)
	}
	return reverse(dedupe(out))
}

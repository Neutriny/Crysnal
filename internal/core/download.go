package core

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"crysnal/internal/fetch"
)

const (
	paperLatestBuildURL = "https://fill.papermc.io/v3/projects/paper/versions/%s/builds/latest"
	purpurVersionURL    = "https://api.purpurmc.org/v2/purpur/%s"
	purpurBuildURL      = "https://api.purpurmc.org/v2/purpur/%s/%s"
	purpurDownloadURL   = "https://api.purpurmc.org/v2/purpur/%s/%s/download"
)

// artifact 描述一个待下载的服务端 jar 及其官方校验值。
type artifact struct {
	URL    string
	SHA1   string
	SHA256 string
	MD5    string
	Size   int64
}

// Download 把 t 核心的 mcVersion 服务端 jar 下载到 dest。
// 先写 dest+".part" 再改名，失败不会留下半个 server.jar 供启动使用。
func Download(ctx context.Context, t Type, mcVersion, dest string) error {
	if !t.Valid() {
		return fmt.Errorf("%w: %q", ErrUnknownCore, t)
	}
	if err := validateVersion(mcVersion); err != nil {
		return err
	}
	if !t.Downloadable() {
		return ErrNotDownloadable
	}

	item, err := fetchArtifact(ctx, t, mcVersion)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return fmt.Errorf("创建实例目录: %w", err)
	}

	tmp := dest + ".part"
	_ = os.Remove(tmp) // 清理上次中断留下的临时文件
	want := fetch.Checksums{SHA1: item.SHA1, SHA256: item.SHA256, MD5: item.MD5, Size: item.Size}
	if err := fetch.File(ctx, item.URL, tmp, want); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("下载 %s %s: %w", t.DisplayName(), mcVersion, err)
	}
	if err := os.Rename(tmp, dest); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("保存服务端 jar: %w", err)
	}
	return nil
}

func fetchArtifact(ctx context.Context, t Type, mcVersion string) (artifact, error) {
	switch t {
	case Vanilla:
		return vanillaArtifact(ctx, mcVersion)
	case Paper:
		return paperArtifact(ctx, mcVersion)
	case Purpur:
		return purpurArtifact(ctx, mcVersion)
	default:
		return artifact{}, fmt.Errorf("%w: %q", ErrUnknownCore, t)
	}
}

func vanillaArtifact(ctx context.Context, mcVersion string) (artifact, error) {
	var manifest struct {
		Versions []struct {
			ID  string `json:"id"`
			URL string `json:"url"`
		} `json:"versions"`
	}
	if err := fetch.JSON(ctx, vanillaManifestURL, &manifest); err != nil {
		return artifact{}, fmt.Errorf("获取 Mojang 版本清单: %w", err)
	}

	var metaURL string
	for _, v := range manifest.Versions {
		if v.ID == mcVersion {
			metaURL = v.URL
			break
		}
	}
	if metaURL == "" {
		return artifact{}, fmt.Errorf("Mojang 版本清单中没有 %s", mcVersion)
	}

	var version struct {
		Downloads struct {
			Server *struct {
				SHA1 string `json:"sha1"`
				Size int64  `json:"size"`
				URL  string `json:"url"`
			} `json:"server"`
		} `json:"downloads"`
	}
	if err := fetch.JSON(ctx, metaURL, &version); err != nil {
		return artifact{}, fmt.Errorf("获取 Minecraft %s 版本信息: %w", mcVersion, err)
	}
	server := version.Downloads.Server
	if server == nil || server.URL == "" {
		return artifact{}, fmt.Errorf("Minecraft %s 没有服务端下载（可能是仅客户端或快照版本）", mcVersion)
	}
	return artifact{URL: server.URL, SHA1: server.SHA1, Size: server.Size}, nil
}

func paperArtifact(ctx context.Context, mcVersion string) (artifact, error) {
	var build struct {
		ID        int    `json:"id"`
		Channel   string `json:"channel"`
		Downloads map[string]struct {
			Name      string `json:"name"`
			Checksums struct {
				SHA256 string `json:"sha256"`
			} `json:"checksums"`
			Size int64  `json:"size"`
			URL  string `json:"url"`
		} `json:"downloads"`
	}
	url := fmt.Sprintf(paperLatestBuildURL, mcVersion)
	if err := fetch.JSON(ctx, url, &build); err != nil {
		return artifact{}, fmt.Errorf("获取 Paper %s 的最新构建: %w", mcVersion, err)
	}

	download, ok := build.Downloads["server:default"]
	if !ok || download.URL == "" {
		return artifact{}, fmt.Errorf("Paper %s 没有可用的服务端构建（该版本可能已停止支持）", mcVersion)
	}
	return artifact{URL: download.URL, SHA256: download.Checksums.SHA256, Size: download.Size}, nil
}

func purpurArtifact(ctx context.Context, mcVersion string) (artifact, error) {
	var version struct {
		Builds struct {
			Latest string `json:"latest"`
		} `json:"builds"`
	}
	if err := fetch.JSON(ctx, fmt.Sprintf(purpurVersionURL, mcVersion), &version); err != nil {
		return artifact{}, fmt.Errorf("获取 Purpur %s 的构建列表: %w", mcVersion, err)
	}
	build := version.Builds.Latest
	if build == "" {
		return artifact{}, fmt.Errorf("Purpur %s 还没有可用构建", mcVersion)
	}

	var info struct {
		Result string `json:"result"`
		MD5    string `json:"md5"`
	}
	if err := fetch.JSON(ctx, fmt.Sprintf(purpurBuildURL, mcVersion, build), &info); err != nil {
		return artifact{}, fmt.Errorf("获取 Purpur %s 构建 %s 的信息: %w", mcVersion, build, err)
	}
	if info.Result != "" && !strings.EqualFold(info.Result, "SUCCESS") {
		return artifact{}, fmt.Errorf("Purpur %s 构建 %s 未成功（%s）", mcVersion, build, info.Result)
	}

	return artifact{
		URL: fmt.Sprintf(purpurDownloadURL, mcVersion, build),
		MD5: info.MD5,
	}, nil
}

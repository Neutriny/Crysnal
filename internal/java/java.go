// Package java 负责发现面板机器上的 Java 运行时
// （扫描 JAVA_HOME、面板下载的 JDK 目录与 PATH）。
package java

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"crysnal/internal/storage"
)

// probeTimeout 单次执行 java -version 的等待上限
const probeTimeout = 5 * time.Second

// maxResults 最多返回的 Java 数量，避免 PATH 里塞满软链接时拖慢接口
const maxResults = 16

// Info 描述一个可用的 Java 运行时。
type Info struct {
	// Version 为 java -version 输出里的版本串，如 25.0.5 或 1.8.0_442
	Version string `json:"version"`
	// Vendor 为发行商，如 OpenJDK / Eclipse Temurin / Oracle
	Vendor string `json:"vendor"`
	// Path 为 java 可执行文件的绝对路径
	Path string `json:"path"`
}

// Detect 扫描 JAVA_HOME 与 PATH 中的 java 可执行文件，失败的候选会被静默跳过。
func Detect(ctx context.Context) []Info {
	seen := make(map[string]struct{})
	items := make([]Info, 0, 4)
	for _, exe := range candidates() {
		// 用绝对路径去重，避免 JAVA_HOME 与面板 JDK 目录指向同一份时重复上报
		canonical := exe
		if abs, err := filepath.Abs(exe); err == nil {
			canonical = abs
		}
		key := strings.ToLower(filepath.Clean(canonical))
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}

		info, err := probe(ctx, exe)
		if err != nil {
			continue
		}
		items = append(items, info)
		if len(items) >= maxResults {
			break
		}
	}

	// 高版本在前，同版本按路径排序保证输出稳定
	sort.Slice(items, func(i, j int) bool {
		if cmp := compareVersion(items[i].Version, items[j].Version); cmp != 0 {
			return cmp > 0
		}
		return items[i].Path < items[j].Path
	})
	return items
}

// CheckPath 校验用户给定的路径是否为可用的 Java 可执行文件。
func CheckPath(ctx context.Context, path string) (Info, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return Info{}, errors.New("路径不能为空")
	}

	abs, err := filepath.Abs(path)
	if err != nil {
		return Info{}, errors.New("路径格式不正确: " + path)
	}

	stat, err := os.Stat(abs)
	if err != nil {
		if os.IsNotExist(err) {
			return Info{}, errors.New("文件不存在: " + abs)
		}
		return Info{}, errors.New("无法读取该路径: " + err.Error())
	}
	if stat.IsDir() {
		return Info{}, fmt.Errorf("这是一个目录，需要指向 %s", exeName())
	}
	if !strings.EqualFold(filepath.Base(abs), exeName()) {
		return Info{}, fmt.Errorf("不是 %s，请选择 Java 的可执行文件", exeName())
	}

	info, err := probe(ctx, abs)
	if err != nil {
		return Info{}, fmt.Errorf("无法执行该 Java: %w", err)
	}
	return info, nil
}

// candidates 返回待探测的 java 可执行文件路径：
// JAVA_HOME 优先，然后是面板下载的 JDK 目录，最后是 PATH。
func candidates() []string {
	name := exeName()
	out := make([]string, 0, 12)
	if home := strings.TrimSpace(os.Getenv("JAVA_HOME")); home != "" {
		out = append(out, filepath.Join(home, "bin", name))
	}
	out = append(out, panelJDKCandidates(name)...)
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		dir = strings.TrimSpace(dir)
		if dir == "" {
			continue
		}
		out = append(out, filepath.Join(dir, name))
	}
	return out
}

// panelJDKCandidates 扫描面板下载目录 CrysnalData/JDK 下按主版本号分目录的 Java。
// 目录不存在时返回空，交给后续的 PATH 探测。
func panelJDKCandidates(name string) []string {
	root := storage.JDKDir()
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil
	}
	out := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		out = append(out, filepath.Join(root, entry.Name(), "bin", name))
	}
	return out
}

// probe 执行 java -version 并解析出版本与发行商。
func probe(ctx context.Context, exe string) (Info, error) {
	if _, err := os.Stat(exe); err != nil {
		return Info{}, err
	}

	ctx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, exe, "-version")
	hideWindow(cmd)
	// java -version 把版本信息写到 stderr，统一用 CombinedOutput 抓
	out, err := cmd.CombinedOutput()
	if err != nil && len(out) == 0 {
		return Info{}, err
	}

	text := string(out)
	version := parseVersion(text)
	if version == "" {
		return Info{}, errors.New("无法解析 Java 版本")
	}

	abs, aerr := filepath.Abs(exe)
	if aerr != nil {
		abs = exe
	}
	return Info{Version: version, Vendor: parseVendor(text), Path: abs}, nil
}

func exeName() string {
	if runtime.GOOS == "windows" {
		return "java.exe"
	}
	return "java"
}

var versionRe = regexp.MustCompile(`version "([^"]+)"`)

// parseVersion 从 `openjdk version "25.0.5" 2025-10-21 LTS` 里取出 25.0.5。
func parseVersion(output string) string {
	if m := versionRe.FindStringSubmatch(output); len(m) == 2 {
		return m[1]
	}
	return ""
}

// vendorKeys 按顺序匹配，先命中者胜出。
var vendorKeys = []struct{ key, name string }{
	{"Temurin", "Eclipse Temurin"},
	{"Adoptium", "Eclipse Temurin"},
	{"AdoptOpenJDK", "AdoptOpenJDK"},
	{"Microsoft", "Microsoft OpenJDK"},
	{"Corretto", "Amazon Corretto"},
	{"Zulu", "Azul Zulu"},
	{"SapMachine", "SAP SapMachine"},
	{"GraalVM", "GraalVM"},
	{"Dragonwell", "Alibaba Dragonwell"},
	{"Liberica", "BellSoft Liberica"},
	{"Kona", "Tencent Kona"},
	{"Java(TM) SE", "Oracle"},
	{"Oracle", "Oracle"},
	{"OpenJDK", "OpenJDK"},
}

// parseVendor 根据 java -version 的输出版本发行商。
func parseVendor(output string) string {
	for _, item := range vendorKeys {
		if strings.Contains(output, item.key) {
			return item.name
		}
	}
	return "未知"
}

// compareVersion 按数字段比较版本号，无法解析的段落按 0 处理。
func compareVersion(a, b string) int {
	as := strings.FieldsFunc(a, func(r rune) bool { return r == '.' || r == '_' || r == '-' || r == '+' })
	bs := strings.FieldsFunc(b, func(r rune) bool { return r == '.' || r == '_' || r == '-' || r == '+' })
	for i := 0; i < len(as) || i < len(bs); i++ {
		var an, bn int
		if i < len(as) {
			an = numeric(as[i])
		}
		if i < len(bs) {
			bn = numeric(bs[i])
		}
		if an != bn {
			if an > bn {
				return 1
			}
			return -1
		}
	}
	return 0
}

func numeric(raw string) int {
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return 0
	}
	return n
}

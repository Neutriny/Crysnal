// Package instance 管理 Minecraft 实例：数据模型、SQLite 持久化与 HTTP 接口。
package instance

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Status 是实例在 servers.status 中的状态。
type Status string

const (
	StatusInstalling Status = "installing"
	StatusStopped    Status = "stopped"
	StatusStarting   Status = "starting"
	StatusRunning    Status = "running"
	StatusStopping   Status = "stopping"
	StatusCrashed    Status = "crashed"
	StatusDeleting   Status = "deleting"
)

// Valid 报告状态是否是数据库允许的取值。
func (s Status) Valid() bool {
	switch s {
	case StatusInstalling, StatusStopped, StatusStarting, StatusRunning,
		StatusStopping, StatusCrashed, StatusDeleting:
		return true
	}
	return false
}

// Instance 是 CrysnalData/Configs/panel.sqlite 中 servers 表的一行。
//
// 字段与数据库列一一对应（JSON 也使用同名的 snake_case），只保存「启动与维护
// 服务端真正需要的结果」：向导里的选择过程（核心是在线下载还是本地文件、Java
// 是面板下载还是扫描到的那一份、用哪个镜像）在创建时就解析成结果，不落盘。
type Instance struct {
	// ID 是自增内部编号，从 1 开始；删除后不复用。
	ID int `json:"id"`
	// PublicID 是暴露给外部（URL、目录名、日志）的随机标识。
	PublicID string `json:"public_id"`
	Name     string `json:"name"`
	Status   Status `json:"status"`
	// Edition 目前固定为 "java"；NULL 表示尚未确定。
	Edition *string `json:"edition"`
	// Version 是 Minecraft 版本，例如 26.2。
	Version string `json:"version"`
	// JarPath 是相对实例目录的 jar 路径，在线核心通常是 server.jar。
	JarPath  string `json:"jar_path"`
	JavaBin  string `json:"java_bin"`
	JavaArgs string `json:"java_args"`
	GamePort int    `json:"game_port"`
	// RconPort 是 RCON 控制台端口，0 表示未启用（落库为 NULL）。
	// 日常控制台走 stdin 管道；RCON 是可选功能，后续在实例设置里按需开启。
	RconPort int `json:"rcon_port"`
	// InstanceDir 是实例目录的绝对路径，默认 CrysnalData/instances/<PublicID>。
	InstanceDir string     `json:"instance_dir"`
	AutoStart   bool       `json:"auto_start"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at"`
	// CoreType 是核心类型（paper / vanilla…），本地核心可能为空。
	CoreType    string `json:"core_type"`
	MemoryMinMb int    `json:"memory_min_mb"`
	MemoryMaxMb int    `json:"memory_max_mb"`
}

// DefaultGamePort 是未指定端口时的默认值。
const DefaultGamePort = 25565

// Core 是创建流程解析出的核心结果。
// 本地核心的 Type/MCVersion 可能为空（用户只给了一个 jar），此时视作类型未知。
type Core struct {
	// Type 是核心类型，如 paper / vanilla。
	Type string `json:"type"`
	// MCVersion 是 Minecraft 版本，如 1.21.4。
	MCVersion string `json:"mcVersion"`
	// JarPath 是启动用的核心 jar 绝对路径：本地核心指向用户选中的文件，
	// 在线核心指向下载落点 <实例目录>/server.jar（尚未下载时也照样记录）。
	JarPath string `json:"jarPath"`
}

// ServerJarName 是面板下载核心时的固定文件名。
const ServerJarName = "server.jar"

// Java 是启动服务端使用的 Java 运行时。
type Java struct {
	// Path 是 java 可执行文件绝对路径，创建时解析好，
	// 面板升级或目录布局变化不影响已建实例。
	Path string `json:"path"`
}

// Memory 是堆内存配置，单位 MB。
type Memory struct {
	MinMb int `json:"minMb"`
	MaxMb int `json:"maxMb"`
}

// JVM 是 JVM 参数配置。
type JVM struct {
	// default / aikar / zgc
	Preset    string `json:"preset"`
	ExtraArgs string `json:"extraArgs"`
}

// CreateRequest 是 POST /api/instances 的请求体，由创建向导的分步表单提交。
// 它是「输入」，允许带上选择过程，落盘前会被解析成 Instance。
type CreateRequest struct {
	Name   string      `json:"name"`
	Dir    string      `json:"dir"`
	Core   CoreRequest `json:"core"`
	Java   JavaRequest `json:"java"`
	Memory Memory      `json:"memory"`
	JVM    JVM         `json:"jvm"`
}

// CoreRequest 是向导「服务端核心」这一步的选择，只在内存里使用。
type CoreRequest struct {
	// online = 在线下载，local = 本地已有 jar
	Source    string `json:"source"`
	CoreType  string `json:"coreType"`
	MCVersion string `json:"mcVersion"`
	LocalPath string `json:"localPath"`
}

// JavaRequest 是向导「Java 来源」这一步的选择，只在内存里使用。
type JavaRequest struct {
	// download = 面板下载，detected = 扫描环境得到，custom = 用户指定路径
	Source       string `json:"source"`
	Version      string `json:"version"`
	DetectedPath string `json:"detectedPath"`
	CustomPath   string `json:"customPath"`
}

var (
	// ErrEmptyName 表示实例名为空。
	ErrEmptyName = errors.New("请输入服务器名")
	// ErrNameTooLong 表示实例名超长。
	ErrNameTooLong = fmt.Errorf("服务器名不能超过 %d 个字符", MaxNameLength)
	// ErrNameReserved 表示使用了 Windows 保留名。
	ErrNameReserved = errors.New("服务器名不能使用 Windows 保留名（如 con、nul、com1）")
)

// MaxNameLength 与前端 INSTANCE_NAME_MAX_LENGTH 保持一致。
const MaxNameLength = 64

// invalidNameChars 是 Windows 文件名禁用字符。
const invalidNameChars = `\/:*?"<>|`

// ValidateName 校验实例名：不能为空、不含 Windows 非法字符、不以空格或点结尾、不是保留名。
// 后端必须独立校验一次，不能只依赖前端。
func ValidateName(name string) error {
	if strings.TrimSpace(name) == "" {
		return ErrEmptyName
	}
	if len([]rune(name)) > MaxNameLength {
		return ErrNameTooLong
	}
	if i := strings.IndexAny(name, invalidNameChars); i >= 0 {
		return fmt.Errorf("服务器名不能包含字符 %q", name[i])
	}
	for _, r := range name {
		if r < 0x20 {
			return errors.New("服务器名不能包含控制字符")
		}
	}
	if strings.HasSuffix(name, " ") || strings.HasSuffix(name, ".") {
		return errors.New("服务器名不能以空格或点结尾")
	}
	if reservedNames[strings.ToLower(name)] {
		return ErrNameReserved
	}
	return nil
}

// reservedNames 是 Windows 不允许作为文件名的设备名。
var reservedNames = func() map[string]bool {
	names := map[string]bool{"con": true, "prn": true, "aux": true, "nul": true}
	for _, prefix := range []string{"com", "lpt"} {
		for i := '1'; i <= '9'; i++ {
			names[prefix+string(i)] = true
		}
	}
	return names
}()

// Validate 校验创建请求，返回的错误信息可直接展示给用户。
func (r CreateRequest) Validate() error {
	if err := ValidateName(r.Name); err != nil {
		return err
	}
	if err := r.Core.validate(); err != nil {
		return err
	}
	if err := r.Java.validate(); err != nil {
		return err
	}
	if r.Memory.MinMb < MinHeapMb {
		return fmt.Errorf("初始内存不能小于 %d MB", MinHeapMb)
	}
	if r.Memory.MaxMb < r.Memory.MinMb {
		return errors.New("最小内存不能大于最大内存")
	}
	switch r.JVM.Preset {
	case "", "default", "aikar", "zgc":
	default:
		return fmt.Errorf("未知的 JVM 预设 %q", r.JVM.Preset)
	}
	return nil
}

// MinHeapMb 与前端 MIN_HEAP_MB 保持一致。
const MinHeapMb = 512

func (c CoreRequest) validate() error {
	switch c.Source {
	case "local":
		if strings.TrimSpace(c.LocalPath) == "" {
			return errors.New("请选择本地的服务端核心文件")
		}
	case "online", "":
		if c.CoreType == "" {
			return errors.New("请选择服务端核心")
		}
		if c.MCVersion == "" {
			return errors.New("请选择 Minecraft 版本")
		}
	default:
		return fmt.Errorf("未知的核心来源 %q", c.Source)
	}
	return nil
}

// javaDownloadVersions 是面板支持的在线下载主版本。
var javaDownloadVersions = map[string]bool{"8": true, "11": true, "17": true, "21": true, "25": true}

func (j JavaRequest) validate() error {
	switch j.Source {
	case "download":
		if !javaDownloadVersions[j.Version] {
			return errors.New("请选择要下载的 Java 版本")
		}
	case "detected":
		if strings.TrimSpace(j.DetectedPath) == "" {
			return errors.New("请选择已安装的 Java")
		}
	case "custom":
		if strings.TrimSpace(j.CustomPath) == "" {
			return errors.New("请填写自定义的 Java 路径")
		}
	default:
		return errors.New("请选择 Java 来源")
	}
	return nil
}

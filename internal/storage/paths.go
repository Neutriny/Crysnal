// Package storage 定义面板数据目录布局：所有运行时数据都在面板目录下的
// CrysnalData 内，跟着面板一起迁移、备份。
package storage

import "path/filepath"

// Root 是面板数据根目录，相对进程工作目录。
const Root = "CrysnalData"

// 数据根目录下的一级目录。
const (
	// ConfigsDirName 存放面板自身配置（panel.sqlite 等）。
	ConfigsDirName = "Configs"
	// JDKDirName 存放面板下载的 Java，按主版本号分目录。
	JDKDirName = "JDK"
	// InstancesDirName 是实例的默认父目录。
	InstancesDirName = "instances"
)

// ConfigsDir 返回配置目录：CrysnalData/Configs。
func ConfigsDir() string { return filepath.Join(Root, ConfigsDirName) }

// JDKDir 返回下载的 Java 根目录：CrysnalData/JDK。
func JDKDir() string { return filepath.Join(Root, JDKDirName) }

// InstancesDir 返回实例默认父目录：CrysnalData/instances。
func InstancesDir() string { return filepath.Join(Root, InstancesDirName) }

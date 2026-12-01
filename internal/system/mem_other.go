//go:build !windows

package system

import (
	"os"
	"strconv"
	"strings"
)

// TotalMemoryMB 返回物理内存总量（MB），读不到时返回 0。
// Linux 读 /proc/meminfo；macOS 等没有该文件的平台返回 0，前端据此隐藏建议值。
func TotalMemoryMB() int {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0
	}
	for line := range strings.SplitSeq(string(data), "\n") {
		if !strings.HasPrefix(line, "MemTotal:") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			return 0
		}
		kb, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil {
			return 0
		}
		return int(kb / 1024)
	}
	return 0
}

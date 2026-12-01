//go:build !windows

package java

import "os/exec"

// hideWindow 在非 Windows 平台无需处理。
func hideWindow(*exec.Cmd) {}

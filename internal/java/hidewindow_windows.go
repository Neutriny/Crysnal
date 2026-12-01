//go:build windows

package java

import (
	"os/exec"
	"syscall"
)

// hideWindow 避免探测 Java 时弹出控制台窗口。
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}

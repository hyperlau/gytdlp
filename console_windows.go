//go:build windows

package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"syscall"
)

var (
	kernel32         = syscall.NewLazyDLL("kernel32.dll")
	allocConsole     = kernel32.NewProc("AllocConsole")
	freeConsole      = kernel32.NewProc("FreeConsole")
	getConsoleWindow = kernel32.NewProc("GetConsoleWindow")
	ownedConsole     bool
)

// GUI 发行程序默认没有控制台，勾选后按需创建。已有终端属于用户，不主动关闭。
func openDebugConsole() (io.WriteCloser, error) {
	handle, _, _ := getConsoleWindow.Call()
	if handle == 0 {
		ok, _, err := allocConsole.Call()
		if ok == 0 {
			return nil, fmt.Errorf("创建调试控制台失败: %w", err)
		}
		ownedConsole = true
	}
	// Go 需要读取权限才能通过 GetConsoleMode 识别控制台并使用 Unicode 输出。
	// 只写句柄会让 UTF-8 日志被按终端当前代码页解码，导致中文乱码。
	out, err := os.OpenFile("CONOUT$", os.O_RDWR, 0)
	if err != nil {
		closeDebugConsole()
		return nil, err
	}
	return out, nil
}

func closeDebugConsole() {
	if ownedConsole {
		freeConsole.Call()
		ownedConsole = false
	}
}

// yt-dlp 的输出通过管道进入界面和调试日志，不另外弹出子进程控制台。
func hideCommandWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}

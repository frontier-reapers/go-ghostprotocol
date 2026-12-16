//go:build windows

package procutil

import (
	"os/exec"
	"syscall"
	"testing"

	"golang.org/x/sys/windows"
)

func TestHideWindowSetsCreateNoWindow(t *testing.T) {
	HideWindow(nil)

	cmd := exec.Command("cmd.exe", "/c", "echo", "ok")
	HideWindow(cmd)
	if cmd.SysProcAttr == nil {
		t.Fatal("expected SysProcAttr to be initialized")
	}
	if !cmd.SysProcAttr.HideWindow {
		t.Fatal("expected HideWindow=true")
	}
	if cmd.SysProcAttr.CreationFlags&windows.CREATE_NO_WINDOW == 0 {
		t.Fatalf("expected CREATE_NO_WINDOW bit set in CreationFlags, got 0x%x", cmd.SysProcAttr.CreationFlags)
	}

	const existingFlag uint32 = 0x00000200
	cmd2 := exec.Command("cmd.exe", "/c", "echo", "ok")
	cmd2.SysProcAttr = &syscall.SysProcAttr{CreationFlags: existingFlag}
	HideWindow(cmd2)
	if !cmd2.SysProcAttr.HideWindow {
		t.Fatal("expected HideWindow=true with pre-existing SysProcAttr")
	}
	if cmd2.SysProcAttr.CreationFlags&existingFlag == 0 {
		t.Fatalf("expected existing CreationFlags bit 0x%x preserved, got 0x%x", existingFlag, cmd2.SysProcAttr.CreationFlags)
	}
	if cmd2.SysProcAttr.CreationFlags&windows.CREATE_NO_WINDOW == 0 {
		t.Fatalf("expected CREATE_NO_WINDOW bit added, got 0x%x", cmd2.SysProcAttr.CreationFlags)
	}
}

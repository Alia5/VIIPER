package install

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/windows"
)

func update(t Target, tag string) error {
	exe, err := download(t, tag)
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, "install", "--quiet", "--install-dir", filepath.Dir(t.Exe))
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow: true,
	}

	return t.Launch(cmd)
}

func RestartViiper(exe string) error {
	cmd := exec.Command(exe, os.Args[1:]...)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: windows.DETACHED_PROCESS,
	}

	return cmd.Start()
}

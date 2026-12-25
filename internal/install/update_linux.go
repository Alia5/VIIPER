package install

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

func update(t Target, tag string) error {
	exe, err := download(t, tag)
	if err != nil {
		return err
	}
	if os.Geteuid() != 0 {
		return t.Launch(exec.Command("pkexec", exe, "install", "--quiet", "--install-dir", filepath.Dir(t.Exe)))
	}

	return t.Launch(exec.Command("systemd-run", "--collect", exe, "install", "--quiet", "--install-dir", filepath.Dir(t.Exe)))
}

func RestartViiper(exe string) error {
	return syscall.Exec(exe, os.Args, os.Environ())
}

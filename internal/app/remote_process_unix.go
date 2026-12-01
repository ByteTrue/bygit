//go:build darwin || dragonfly || freebsd || linux || netbsd || openbsd || solaris || aix

package app

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
	"time"
)

func prepareRemoteProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return os.ErrProcessDone
		}
		err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		if errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		}
		return err
	}
	cmd.WaitDelay = 250 * time.Millisecond
}

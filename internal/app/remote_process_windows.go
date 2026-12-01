//go:build windows

package app

import (
	"os"
	"os/exec"
	"strconv"
	"time"
)

func prepareRemoteProcess(cmd *exec.Cmd) {
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return os.ErrProcessDone
		}
		if err := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid)).Run(); err != nil {
			return err
		}
		return nil
	}
	cmd.WaitDelay = 250 * time.Millisecond
}

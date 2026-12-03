//go:build unix

package camp

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

// A go test command also starts a test binary. Cancel both on Escape.
func prepareTestCommand(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		if errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		}
		return err
	}
}

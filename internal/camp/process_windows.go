package camp

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
)

// go test starts a separate test binary. Stop the tree before removing
// the temporary module, whose directory the binary holds open on Windows.
func prepareTestCommand(cmd *exec.Cmd) {
	cmd.Cancel = func() error {
		taskkill := filepath.Join(os.Getenv("SystemRoot"), "System32", "taskkill.exe")
		if err := exec.Command(taskkill, "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid)).Run(); err != nil {
			return cmd.Process.Kill()
		}
		return nil
	}
}

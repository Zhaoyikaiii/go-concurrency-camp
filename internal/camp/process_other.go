//go:build !unix && !windows

package camp

import "os/exec"

// CommandContext supplies the operating system's default cancellation.
func prepareTestCommand(*exec.Cmd) {}

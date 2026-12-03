// Package clipboard writes a tutor prompt to the user's clipboard.
package clipboard

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"concurrency.camp/internal/i18n"
)

// Pass only the prompt on stdin, preserving Unicode, quotes and line breaks.
const windowsCopy = "$ErrorActionPreference='Stop'; [Console]::InputEncoding=[System.Text.UTF8Encoding]::new($false); Set-Clipboard -Value ([Console]::In.ReadToEnd())"

func Write(ctx context.Context, text string) error {
	if Remote() {
		return errors.New(i18n.Text("clipboard.ssh.clientRequired"))
	}
	for _, args := range commands(runtime.GOOS) {
		bin, err := exec.LookPath(args[0])
		if err != nil {
			continue
		}
		cmd := exec.CommandContext(ctx, bin, args[1:]...)
		cmd.Stdin = strings.NewReader(text)
		if args[0] == "pbcopy" {
			cmd.Env = append(os.Environ(), "LC_ALL=en_US.UTF-8")
		}
		if err := cmd.Run(); err != nil {
			return fmt.Errorf(i18n.Text("clipboard.copy.failed"), args[0], err)
		}
		return nil
	}
	return errors.New(i18n.Text("clipboard.command.missing"))
}

func commands(goos string) [][]string {
	powershell := []string{"powershell.exe", "-NoLogo", "-NoProfile", "-NonInteractive", "-STA", "-Command", windowsCopy}
	switch goos {
	case "windows":
		return [][]string{powershell}
	case "darwin":
		return [][]string{{"pbcopy"}}
	default:
		var cmds [][]string
		if os.Getenv("WSL_DISTRO_NAME") != "" || os.Getenv("WSL_INTEROP") != "" {
			cmds = append(cmds, powershell)
		}
		if os.Getenv("WAYLAND_DISPLAY") != "" {
			cmds = append(cmds, []string{"wl-copy", "--type", "text/plain;charset=utf-8"})
		}
		if os.Getenv("DISPLAY") != "" {
			cmds = append(cmds, []string{"xclip", "-selection", "clipboard"}, []string{"xsel", "--clipboard", "--input"})
		}
		return cmds
	}
}

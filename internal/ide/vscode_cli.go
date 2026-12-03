package ide

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"concurrency.camp/internal/i18n"
)

type vscodeCLI struct{ bin, script string }

func (cli vscodeCLI) command(ctx context.Context, args ...string) *exec.Cmd {
	if cli.script == "" {
		return exec.CommandContext(ctx, cli.bin, args...)
	}
	cmd := exec.CommandContext(ctx, cli.bin, append([]string{cli.script}, args...)...)
	cmd.Env = append(cmd.Environ(), "ELECTRON_RUN_AS_NODE=1", "VSCODE_DEV=")
	return cmd
}

// The Windows CLI wrapper forwards %* through cmd.exe, which can corrupt or
// truncate long encoded prompts. Use the same Node CLI entry point directly.
var windowsCodeEntry = regexp.MustCompile(`(?i)"%~dp0\.\.\\(Code(?: - Insiders)?\.exe)"\s+"%~dp0\.\.\\((?:[0-9a-f]+\\)?resources\\app\\out\\cli\.js)"`)

func vscodeCommand(bin string) (vscodeCLI, error) {
	if runtime.GOOS != "windows" {
		return vscodeCLI{bin: bin}, nil
	}
	base := commandName(bin)
	if strings.EqualFold(filepath.Ext(bin), ".exe") && (base == "code" || base == "code - insiders") {
		wrapper := filepath.Join(filepath.Dir(bin), "bin", strings.ReplaceAll(base, " ", "")+".cmd")
		if _, err := os.Stat(wrapper); err == nil {
			bin = wrapper
		}
	}
	if !strings.EqualFold(filepath.Ext(bin), ".cmd") {
		return vscodeCLI{bin: bin}, nil
	}
	data, err := os.ReadFile(bin)
	if err != nil {
		return vscodeCLI{}, err
	}
	match := windowsCodeEntry.FindSubmatch(data)
	if match == nil {
		return vscodeCLI{}, fmt.Errorf(i18n.Text("ide.vscode.unknownCLI"), bin)
	}
	root := filepath.Dir(filepath.Dir(bin))
	return vscodeCLI{filepath.Join(root, string(match[1])), filepath.Join(root, string(match[2]))}, nil
}

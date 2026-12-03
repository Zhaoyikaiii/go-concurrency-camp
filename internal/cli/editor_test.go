package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestConfigEditorListsValidatesAndResets(t *testing.T) {
	root, registry := setupLanguageCLI(t)
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("PATHEXT", ".EXE")
	for _, key := range []string{"VISUAL", "EDITOR", "TERM_PROGRAM", "ZED_TERM", "TERMINAL_EMULATOR", "SSH_CONNECTION", "SSH_CLIENT", "SSH_TTY"} {
		t.Setenv(key, "")
	}
	name := "code"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	if err := os.WriteFile(filepath.Join(dir, name), nil, 0755); err != nil {
		t.Fatal(err)
	}
	run := func(wantCode int, args ...string) string {
		t.Helper()
		var output bytes.Buffer
		code := Main(t.Context(), registry, append([]string{"config", "editor"}, args...), nil, &output, &output)
		if code != wantCode {
			t.Fatalf("config editor %v: exit %d, %s", args, code, output.String())
		}
		return output.String()
	}
	if out := run(0); !strings.Contains(out, "auto") || !strings.Contains(out, "code  VS Code") {
		t.Fatal(out)
	}
	if _, err := os.Stat(filepath.Join(root, ".camp", "answers.db")); !os.IsNotExist(err) {
		t.Fatal("listing created the database", err)
	}
	run(0, "code")
	run(1, "missing")
	if !strings.Contains(run(0), "Saved editor  code") {
		t.Fatal("the previous selection was lost")
	}
	run(0, "auto")
	if !strings.Contains(run(0), "Saved editor  auto") {
		t.Fatal("reset did not restore auto")
	}
}

package ide

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"concurrency.camp/internal/history"
)

func TestDiscoveryUsesOnlyAvailableEditors(t *testing.T) {
	root, bin := t.TempDir(), t.TempDir()
	for _, key := range []string{"VISUAL", "EDITOR", "TERM_PROGRAM", "ZED_TERM", "TERMINAL_EMULATOR", "VSCODE_GIT_ASKPASS_NODE", "SSH_CONNECTION", "SSH_CLIENT", "SSH_TTY"} {
		t.Setenv(key, "")
	}
	t.Setenv("PATH", bin)
	t.Setenv("PATHEXT", ".EXE")
	install := func(name string) string {
		t.Helper()
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		path := filepath.Join(bin, name)
		if err := os.WriteFile(path, nil, 0755); err != nil {
			t.Fatal(err)
		}
		return path
	}
	current := func() Services {
		t.Helper()
		s, err := Configured(t.Context(), root, "")
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	if s := (Inventory{}).Resolve(""); s.EditorName != "" || s.Editor == nil || s.MentorEditor != nil {
		t.Fatalf("unexpected empty inventory target: %+v", s)
	}
	install("zed")
	if s := current(); s.EditorName != "Zed" || s.Agent == nil {
		t.Fatalf("single installed editor: %+v", s)
	}
	code := install("code")
	if s := current(); len(s.Choices) != 2 {
		t.Fatalf("ambiguous inventory: %+v", s)
	}
	t.Setenv("TERM_PROGRAM", "zed")
	if s := current(); s.EditorName != "Zed" || s.Source != "integrated terminal" {
		t.Fatalf("host selection: %+v", s)
	}
	d := Discover(t.Context(), root, "")
	if _, err := d.Save(t.Context(), root, "code"); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Save(t.Context(), root, filepath.Join(bin, "custom")); err == nil {
		t.Fatal("saved a value outside the inventory")
	}
	if s := current(); s.EditorName != "VS Code" || s.Source != "saved preference" || s.Agent == nil {
		t.Fatalf("saved selection: %+v", s)
	}
	if err := os.Remove(code); err != nil {
		t.Fatal(err)
	}
	if s := current(); s.EditorName != "Zed" {
		t.Fatalf("missing saved editor: %+v", s)
	}
	if saved, err := history.EditorPreference(t.Context(), root); err != nil || saved != "code" {
		t.Fatalf("automatic selection rewrote %q: %v", saved, err)
	}
	t.Setenv("TERM_PROGRAM", "")
	t.Setenv("VISUAL", install("custom"))
	if s := current(); s.Source != "VISUAL" || s.EditorName != "custom" {
		t.Fatalf("custom editor: %+v", s)
	}
}

func TestJetBrainsTerminalDetection(t *testing.T) {
	for _, key := range []string{"TERM_PROGRAM", "ZED_TERM", "TERMINAL_EMULATOR", "__INTELLIJ_COMMAND_HISTFILE__", "VSCODE_GIT_ASKPASS_NODE"} {
		t.Setenv(key, "")
	}
	unused := func() string { t.Fatal("probed a non-JetBrains terminal"); return "" }
	if got := terminalEditor(unused); got != "" {
		t.Fatal(got)
	}
	t.Setenv("TERM_PROGRAM", "vscode")
	if got := terminalEditor(unused); got != "code" {
		t.Fatal(got)
	}
	t.Setenv("TERM_PROGRAM", "")
	t.Setenv("TERMINAL_EMULATOR", "JetBrains-JediTerm")
	noParent := func() string { return "" }
	t.Setenv("__INTELLIJ_COMMAND_HISTFILE__", "/config/JetBrains/PyCharm2026.2/terminal/history/demo")
	if got := terminalEditor(noParent); got != "" {
		t.Fatalf("selected %q for PyCharm", got)
	}
	t.Setenv("__INTELLIJ_COMMAND_HISTFILE__", "/config/JetBrains/GoLand2026.2/terminal/history/demo")
	if got := terminalEditor(noParent); got != "goland" {
		t.Fatal(got)
	}
	path := "C:/Go tools/GoLand/bin/goland64.exe"
	t.Setenv("__INTELLIJ_COMMAND_HISTFILE__", "")
	if got := terminalEditor(func() string { return path }); got != path {
		t.Fatal(got)
	}
}

package ide

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestWindowsZedLauncher(t *testing.T) {
	local := t.TempDir()
	app := filepath.Join(local, "My Apps", "Zed.exe")
	installBin := filepath.Join(filepath.Dir(app), "bin")
	if err := os.MkdirAll(installBin, 0755); err != nil {
		t.Fatal(err)
	}
	installed := filepath.Join(installBin, "Zed.exe")
	if err := os.WriteFile(installed, nil, 0755); err != nil {
		t.Fatal(err)
	}
	pathDir := t.TempDir()
	t.Setenv("PATH", pathDir)
	t.Setenv("PATHEXT", ".EXE")

	loc := Location{Path: filepath.Join(local, "Go 练习", "exercise.go"), Line: 8, Column: 2}
	check := func(wantPath string) {
		t.Helper()
		provider := zedLauncher
		provider.candidates = func(name string) []string {
			return windowsZedCandidates(name, func() string { return app })
		}
		editor := localEditor{name: "zed", options: []string{"--wait"}, launcher: provider}
		open, err := editor.OpenFile(t.Context(), loc)
		if err != nil {
			t.Fatal(err)
		}
		cmd := open.(terminalCommand)
		wantArgs := []string{"--wait", loc.Path + ":8:2"}
		if !strings.EqualFold(cmd.Path, wantPath) || !slices.Equal(cmd.Args[1:], wantArgs) {
			t.Fatalf("got %q, want %q with arguments %q", cmd.Args, wantPath, wantArgs)
		}
	}
	check(installed)
	pathLauncher := filepath.Join(pathDir, "zed.exe")
	if err := os.WriteFile(pathLauncher, nil, 0755); err != nil {
		t.Fatal(err)
	}
	check(pathLauncher)
}

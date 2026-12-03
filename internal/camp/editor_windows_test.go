package camp

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestWindowsZedLauncher(t *testing.T) {
	local := t.TempDir()
	installBin := filepath.Join(local, "Programs", "Zed", "bin")
	if err := os.MkdirAll(installBin, 0755); err != nil {
		t.Fatal(err)
	}
	installed := filepath.Join(installBin, "Zed.exe")
	writeFile(t, installed, "")
	t.Setenv("LOCALAPPDATA", local)
	pathDir := t.TempDir()
	t.Setenv("PATH", pathDir)
	t.Setenv("PATHEXT", ".EXE")

	loc := fileLocation{path: filepath.Join(local, "Go 练习", "exercise.go"), line: 8, column: 2}
	check := func(wantPath string) {
		t.Helper()
		cmd, err := editorCommand("zed --wait", loc)
		if err != nil {
			t.Fatal(err)
		}
		wantArgs := []string{"--wait", loc.path + ":8:2"}
		if !strings.EqualFold(cmd.Path, wantPath) || !slices.Equal(cmd.Args[1:], wantArgs) {
			t.Fatalf("got %q, want %q with arguments %q", cmd.Args, wantPath, wantArgs)
		}
	}
	check(installed)
	pathLauncher := filepath.Join(pathDir, "zed.exe")
	writeFile(t, pathLauncher, "")
	check(pathLauncher)
}

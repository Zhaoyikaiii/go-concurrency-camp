package ide

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGoLandAncestor(t *testing.T) {
	const path = `C:\Dev Tools\JetBrains\GoLand\bin\GoLand64.exe`
	chain := []string{"", path, `C:\Program Files\PowerShell\pwsh.exe`, "go.exe"}
	lookup := func(pid uint32) (string, uint32) { return chain[pid], pid - 1 }
	if got := goLandAncestor(3, lookup); got != path {
		t.Fatal(got)
	}
	chain[1] = `C:\Dev Tools\JetBrains\PyCharm\bin\pycharm64.exe`
	if got := goLandAncestor(3, lookup); got != "" {
		t.Fatalf("detected %q for PyCharm", got)
	}
}

func TestReadWindowsProcess(t *testing.T) {
	path, parent := windowsProcess(uint32(os.Getpid()))
	exe, err := os.Executable()
	if err != nil || !strings.EqualFold(filepath.Clean(path), filepath.Clean(exe)) || int(parent) != os.Getppid() {
		t.Fatalf("native process lookup returned %q, parent %d, expected %q, parent %d", path, parent, exe, os.Getppid())
	}
}

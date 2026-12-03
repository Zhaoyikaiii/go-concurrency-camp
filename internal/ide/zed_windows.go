package ide

import (
	"os/exec"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

func zedLauncherCandidates(name string) []string {
	return windowsZedCandidates(name, registeredZedImage)
}

func windowsZedCandidates(name string, image func() string) []string {
	if !strings.EqualFold(name, "zed") && !strings.EqualFold(name, "zed.exe") {
		return []string{name}
	}
	if _, err := exec.LookPath(name); err == nil {
		return []string{name}
	}
	if app := image(); filepath.IsAbs(app) {
		return []string{name, filepath.Join(filepath.Dir(app), "bin", filepath.Base(app))}
	}
	return []string{name}
}

func registeredZedImage() string {
	key, err := registry.OpenKey(registry.CLASSES_ROOT, `zed\shell\open\command`, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer key.Close()
	value, typ, err := key.GetStringValue("")
	if err == nil && typ == registry.EXPAND_SZ {
		value, err = registry.ExpandString(value)
	}
	if err != nil {
		return ""
	}
	args, err := windows.DecomposeCommandLine(value)
	if err != nil || len(args) == 0 {
		return ""
	}
	return args[0]
}

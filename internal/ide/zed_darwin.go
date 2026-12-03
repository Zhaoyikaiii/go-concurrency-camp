package ide

import (
	"os"
	"path/filepath"
	"strings"
)

func zedLauncherCandidates(name string) []string {
	names := []string{name}
	if !strings.EqualFold(name, "zed") {
		return names
	}
	const cli = "Zed.app/Contents/MacOS/cli"
	if home, err := os.UserHomeDir(); err == nil && filepath.IsAbs(home) {
		names = append(names, filepath.Join(home, "Applications", cli))
	}
	return append(names, filepath.Join("/Applications", cli))
}

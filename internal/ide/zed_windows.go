package ide

import (
	"os"
	"path/filepath"
	"strings"
)

func zedLauncherCandidates(name string) []string {
	if strings.EqualFold(name, "zed") || strings.EqualFold(name, "zed.exe") {
		if local := os.Getenv("LOCALAPPDATA"); filepath.IsAbs(local) {
			return []string{name, filepath.Join(local, "Programs", "Zed", "bin", "Zed.exe")}
		}
	}
	return []string{name}
}

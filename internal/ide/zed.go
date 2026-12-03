package ide

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"concurrency.camp/internal/i18n"
)

var zedLauncher = launcher{
	label: "Zed",
	candidates: func(name string) []string {
		names := []string{name}
		if runtime.GOOS == "windows" && (strings.EqualFold(name, "zed") || strings.EqualFold(name, "zed.exe")) {
			if local := os.Getenv("LOCALAPPDATA"); filepath.IsAbs(local) {
				names = append(names, filepath.Join(local, "Programs", "Zed", "bin", "Zed.exe"))
			}
		}
		return names
	},
	locationArgs: func(loc Location) []string { return []string{loc.Path + loc.Suffix()} },
	agent:        func(editor localEditor) DraftOpener { return localZed{editor} },
}

type localZed struct{ localEditor }

func (localZed) Name() string { return "Zed Agent" }

func (z localZed) OpenDraft(ctx context.Context, d Draft) error {
	bin, err := z.executable()
	if err != nil {
		return fmt.Errorf(i18n.Text("ide.zed.launcherMissing"), z.name)
	}
	if err := exec.CommandContext(ctx, bin, draftURL(d)).Run(); err != nil {
		return fmt.Errorf(i18n.Text("ide.zed.sendDraft"), err)
	}
	return nil
}

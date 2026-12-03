package ide

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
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
		return fmt.Errorf("找不到 Zed 启动器 %q。请安装 Zed CLI，或设置 CAMP_AI_MODEL 使用 API 导师", z.name)
	}
	if err := exec.CommandContext(ctx, bin, draftURL(d)).Run(); err != nil {
		return fmt.Errorf("向 Zed 投递 Agent 草稿：%w", err)
	}
	return nil
}

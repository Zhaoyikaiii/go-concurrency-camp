package ide

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

var zedLauncher = launcher{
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

func draftURL(folder string, d Draft) string {
	prompt := fmt.Sprintf("本次辅导目录：%s\n请先核对当前工作区名称。如果不一致，请停止并提醒我切换窗口。\n\n我在练习 %s「%s」。请阅读 %s，只用中文给我一个可以验证的提示。由我修改答案，不要编辑文件或运行命令。\n\n我的问题：%s", folder, d.LessonID, d.Title, strings.Join(d.Materials[:], "、"), d.Question)
	return "zed://agent?prompt=" + url.QueryEscape(prompt)
}

type localZed struct{ localEditor }

func (localZed) Name() string { return "Zed Agent" }

func (z localZed) OpenDraft(ctx context.Context, study string, d Draft) error {
	bin, err := z.executable()
	if err != nil {
		return fmt.Errorf("找不到 Zed 启动器 %q。请安装 Zed CLI，或设置 CAMP_AI_MODEL 使用 API 导师", z.name)
	}
	// A URI and a path in one CLI invocation would ignore the path. Open the
	// study workspace before handing off the draft to Zed's active panel.
	if err := exec.CommandContext(ctx, bin, "--classic", study).Run(); err != nil {
		return fmt.Errorf("打开辅导资料副本：%w", err)
	}
	if err := exec.CommandContext(ctx, bin, draftURL(filepath.Base(study), d)).Run(); err != nil {
		return fmt.Errorf("打开 Zed Agent：%w", err)
	}
	return nil
}

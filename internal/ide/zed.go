package ide

import (
	"context"
	"fmt"
	"os/exec"

	"concurrency.camp/internal/i18n"
)

var zedLauncher = launcher{
	label:        "Zed",
	candidates:   zedLauncherCandidates,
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

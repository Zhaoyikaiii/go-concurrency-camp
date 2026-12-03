package ide

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"

	"concurrency.camp/internal/i18n"
)

type vscodeAgent struct{ localEditor }

func (v vscodeAgent) Name() string { return "VS Code Agents" }

func (v vscodeAgent) OpenDraft(ctx context.Context, d Draft) error {
	bin, err := v.executable()
	if err != nil {
		return err
	}
	cli, err := vscodeCommand(bin)
	if err != nil {
		return err
	}
	if err := cli.checkAgentsVersion(ctx); err != nil {
		return err
	}
	flag := "--open-url"
	if strings.Contains(filepath.ToSlash(bin), "/remote-cli/") {
		flag = "--openExternal"
	}
	if err := cli.command(ctx, flag, v.draftURL(d)).Run(); err != nil {
		return fmt.Errorf(i18n.Text("ide.vscode.openFailed"), err)
	}
	return nil
}

func (v vscodeAgent) draftURL(d Draft) string {
	scheme := "vscode"
	if strings.Contains(commandName(v.name), "insiders") {
		scheme = "vscode-insiders"
	}
	return scheme + "://agents/new?prompt=" + strings.ReplaceAll(url.QueryEscape(d.Prompt()), "+", "%20")
}

func (cli vscodeCLI) checkAgentsVersion(ctx context.Context) error {
	version, err := cli.command(ctx, "--version").Output()
	if err != nil {
		return fmt.Errorf(i18n.Text("ide.vscode.readVersion"), err)
	}
	var major, minor int
	n, _ := fmt.Sscanf(strings.TrimSpace(string(version)), "%d.%d.", &major, &minor)
	if n != 2 || major < 1 || major == 1 && minor < 140 {
		return errors.New(i18n.Text("ide.vscode.update"))
	}
	return nil
}

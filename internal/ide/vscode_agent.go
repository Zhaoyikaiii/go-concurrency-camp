package ide

import (
	"context"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"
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
		return fmt.Errorf("打开 VS Code Agents 草稿失败，可用 c 复制提示词：%w", err)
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
		return fmt.Errorf("无法读取 VS Code 版本，可用 c 复制提示词：%w", err)
	}
	var major, minor int
	n, _ := fmt.Sscanf(strings.TrimSpace(string(version)), "%d.%d.", &major, &minor)
	if n != 2 || major < 1 || major == 1 && minor < 140 {
		return fmt.Errorf("VS Code 1.140 及以上支持导师草稿，可用 c 复制提示词到聊天中")
	}
	return nil
}

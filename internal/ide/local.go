package ide

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"concurrency.camp/internal/i18n"
)

// A launcher describes the small part of local file opening specific to an IDE.
type launcher struct {
	id           string
	label        string
	candidates   func(string) []string
	locationArgs func(Location) []string
	agent        func(localEditor) DraftOpener
}

type localEditor struct {
	name     string
	options  []string
	launcher launcher
}

func (e localEditor) executable() (string, error) {
	names := []string{e.name}
	if e.launcher.candidates != nil {
		names = e.launcher.candidates(e.name)
	}
	for _, candidate := range names {
		if bin, err := exec.LookPath(candidate); err == nil {
			return bin, nil
		}
	}
	return "", fmt.Errorf(i18n.Text("ide.launcher.missing"), e.name)
}

func (e localEditor) arguments(loc Location) []string {
	args := append([]string(nil), e.options...)
	replace := strings.NewReplacer("{file}", loc.Path, "{line}", strconv.Itoa(max(1, loc.Line)), "{column}", strconv.Itoa(max(1, loc.Column)))
	customPath := false
	for i, arg := range args {
		customPath = customPath || strings.Contains(arg, "{file}")
		args[i] = replace.Replace(arg)
	}
	if customPath {
		return args
	}
	if loc.Line > 0 && e.launcher.locationArgs != nil {
		return append(args, e.launcher.locationArgs(loc)...)
	}
	return append(args, loc.Path)
}

func (e localEditor) OpenFile(ctx context.Context, loc Location) (Command, error) {
	bin, err := e.executable()
	if err != nil {
		return nil, err
	}
	return terminalCommand{exec.CommandContext(ctx, bin, e.arguments(loc)...)}, nil
}

type invalidEditor struct{ err error }

func (e invalidEditor) OpenFile(context.Context, Location) (Command, error) { return nil, e.err }

func commandName(path string) string {
	base := strings.ToLower(filepath.Base(path))
	return strings.TrimSuffix(base, filepath.Ext(base))
}

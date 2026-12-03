package camp

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"unicode"
)

func preferredEditor() string {
	for _, key := range []string{"CAMP_EDITOR", "VISUAL", "EDITOR"} {
		if value := strings.TrimSpace(os.Getenv(key)); value != "" {
			return value
		}
	}
	switch strings.ToLower(os.Getenv("TERM_PROGRAM")) {
	case "zed":
		return "zed"
	case "vscode":
		return "code"
	}
	if os.Getenv("ZED_TERM") == "true" {
		return "zed"
	}
	if runtime.GOOS == "windows" {
		return "notepad"
	}
	return "vi"
}

// An editor setting is an executable and optional arguments. Support quoted
// paths with spaces and preserve Windows backslashes without invoking a shell.
func editorWords(setting string) ([]string, error) {
	if _, err := exec.LookPath(setting); err == nil {
		return []string{setting}, nil
	}
	var words []string
	var word strings.Builder
	var quote rune
	var started bool
	for _, ch := range setting {
		switch {
		case quote != 0 && ch == quote:
			quote = 0
		case quote == 0 && (ch == '"' || ch == '\''):
			quote = ch
			started = true
		case quote == 0 && unicode.IsSpace(ch):
			if started {
				words = append(words, word.String())
				word.Reset()
				started = false
			}
		default:
			word.WriteRune(ch)
			started = true
		}
	}
	if quote != 0 {
		return nil, fmt.Errorf("编辑器命令的引号未闭合")
	}
	if started {
		words = append(words, word.String())
	}
	if len(words) == 0 || words[0] == "" {
		return nil, fmt.Errorf("请用 CAMP_EDITOR 指定编辑器命令")
	}
	return words, nil
}

func editor(loc fileLocation) (*exec.Cmd, error) {
	return editorCommand(preferredEditor(), loc)
}

func editorCommand(setting string, loc fileLocation) (*exec.Cmd, error) {
	words, err := editorWords(setting)
	if err != nil {
		return nil, err
	}
	name := words[0]
	if name == "vscode" {
		name = "code"
	}
	candidates := []string{name}
	if runtime.GOOS == "windows" && (strings.EqualFold(name, "zed") || strings.EqualFold(name, "zed.exe")) {
		// An existing IDE terminal may not have Zed's bin directory on PATH.
		if local := os.Getenv("LOCALAPPDATA"); filepath.IsAbs(local) {
			candidates = append(candidates, filepath.Join(local, "Programs", "Zed", "bin", "Zed.exe"))
		}
	}
	if name == "goland" {
		candidates = append(candidates, "goland.sh", "goland64.exe")
	}
	for _, candidate := range candidates {
		if bin, err := exec.LookPath(candidate); err == nil {
			return exec.Command(bin, editorArgs(candidate, words[1:], loc)...), nil
		}
	}
	return nil, fmt.Errorf("找不到启动器 %q。请设置 CAMP_EDITOR，或在 IDE 终端用 show 查看路径", name)
}

func editorArgs(name string, options []string, loc fileLocation) []string {
	args := append([]string(nil), options...)
	line, column := strconv.Itoa(max(1, loc.line)), strconv.Itoa(max(1, loc.column))
	replace := strings.NewReplacer("{file}", loc.path, "{line}", line, "{column}", column)
	hasFile := false
	for i, arg := range args {
		hasFile = hasFile || strings.Contains(arg, "{file}")
		args[i] = replace.Replace(arg)
	}
	if hasFile {
		return args
	}
	if loc.line > 0 {
		base := strings.ToLower(filepath.Base(name))
		base = strings.TrimSuffix(base, filepath.Ext(base))
		switch base {
		case "zed", "zed-preview", "zeditor":
			return append(args, loc.path+loc.suffix())
		case "code", "code-insiders":
			return append(args, "--goto", loc.path+loc.suffix())
		case "goland", "goland64":
			args = append(args, "--line", line)
			if loc.column > 0 {
				args = append(args, "--column", column)
			}
		case "vi", "vim", "nvim":
			args = append(args, "+"+line)
		}
	}
	return append(args, loc.path)
}

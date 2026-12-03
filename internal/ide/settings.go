package ide

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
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

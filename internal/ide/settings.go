package ide

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"unicode"

	"concurrency.camp/internal/i18n"
)

type editorSetting struct{ command, source string }

func editorSettings() (file, mentor editorSetting) {
	if value := strings.TrimSpace(os.Getenv("CAMP_EDITOR")); value != "" {
		configured := editorSetting{value, "CAMP_EDITOR"}
		return configured, configured
	}
	host := terminalEditor(findGoLandParent)
	for _, key := range []string{"VISUAL", "EDITOR"} {
		if value := strings.TrimSpace(os.Getenv(key)); value != "" {
			configured := editorSetting{value, key}
			if host != "" {
				return configured, editorSetting{host, i18n.Text("ide.source.terminal")}
			}
			return configured, configured
		}
	}
	if host != "" {
		detected := editorSetting{host, i18n.Text("ide.source.terminal")}
		return detected, detected
	}
	fallback := editorSetting{command: "vi"}
	if runtime.GOOS == "windows" {
		fallback.command = "notepad"
	}
	return fallback, fallback
}

func terminalEditor(goLandParent func() string) string {
	switch strings.ToLower(os.Getenv("TERM_PROGRAM")) {
	case "zed":
		return "zed"
	case "vscode":
		askpass := strings.ToLower(filepath.ToSlash(os.Getenv("VSCODE_GIT_ASKPASS_NODE")))
		if strings.Contains(askpass, "/code-insiders/") || strings.Contains(askpass, "/visual studio code - insiders.app/") || commandName(askpass) == "code - insiders" {
			return "code-insiders"
		}
		return "code"
	}
	if strings.HasPrefix(strings.ToLower(os.Getenv("TERMINAL_EMULATOR")), "jetbrains-") {
		if path := goLandParent(); path != "" {
			return path
		}
		if goLandHistoryPath(os.Getenv("__INTELLIJ_COMMAND_HISTFILE__")) {
			return "goland"
		}
		return ""
	}
	if os.Getenv("ZED_TERM") == "true" {
		return "zed"
	}
	return ""
}

// JetBrains terminals share an emulator name across products. The history file
// may additionally name the product's per-version configuration directory.
func goLandHistoryPath(path string) bool {
	parts := strings.Split(strings.ToLower(strings.ReplaceAll(path, "\\", "/")), "/")
	for i := 0; i+2 < len(parts); i++ {
		version, ok := strings.CutPrefix(parts[i+1], "goland")
		if ok && parts[i] == "jetbrains" && parts[i+2] == "terminal" && len(version) > 0 && version[0] >= '0' && version[0] <= '9' {
			return true
		}
	}
	return false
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
		return nil, errors.New(i18n.Text("ide.command.unclosedQuote"))
	}
	if started {
		words = append(words, word.String())
	}
	if len(words) == 0 || words[0] == "" {
		return nil, errors.New(i18n.Text("ide.command.empty"))
	}
	return words, nil
}

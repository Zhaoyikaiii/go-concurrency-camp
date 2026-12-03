package ide

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

func editorArgs(name string, options []string, loc Location) []string {
	return (localEditor{name, options, fileLaunchers[commandName(name)]}).arguments(loc)
}

func TestEditorArguments(t *testing.T) {
	file := filepath.Join(t.TempDir(), "Go 练习", "a & b.go")
	loc := Location{file, 23, 7}
	for _, tc := range []struct {
		name          string
		options, want []string
	}{
		{"zed", nil, []string{file + ":23:7"}},
		{"code", []string{"--wait"}, []string{"--wait", "--goto", file + ":23:7"}},
		{"code-insiders.cmd", nil, []string{"--goto", file + ":23:7"}},
		{"goland.sh", nil, []string{"--line", "23", "--column", "7", file}},
		{"goland64.exe", nil, []string{"--line", "23", "--column", "7", file}},
		{"vim", nil, []string{"+23", file}},
		{"custom", nil, []string{file}},
		{"custom", []string{"--open", "{file}", "--at={line}:{column}"}, []string{"--open", file, "--at=23:7"}},
	} {
		if got := editorArgs(tc.name, tc.options, loc); !slices.Equal(got, tc.want) {
			t.Errorf("%s arguments %q, want %q", tc.name, got, tc.want)
		}
	}
	for _, name := range []string{"zed", "code", "goland"} {
		if got := editorArgs(name, nil, Location{Path: file}); !slices.Equal(got, []string{file}) {
			t.Errorf("file-only %s: %q", name, got)
		}
	}
	if got := editorArgs("goland", nil, Location{Path: file, Line: 2}); !slices.Equal(got, []string{"--line", "2", file}) {
		t.Errorf("line only: %q", got)
	}
	if got := editorArgs("custom", []string{"{file}:{line}:{column}"}, Location{Path: file}); !slices.Equal(got, []string{file + ":1:1"}) {
		t.Errorf("template default: %q", got)
	}
}

func TestEditorCommandSelection(t *testing.T) {
	for _, key := range []string{"CAMP_EDITOR", "VISUAL", "EDITOR"} {
		t.Setenv(key, "")
	}
	t.Setenv("TERM_PROGRAM", "zed")
	if got, _ := editorSettings(); got.command != "zed" {
		t.Fatal(got)
	}
	t.Setenv("TERM_PROGRAM", "vscode")
	t.Setenv("VSCODE_GIT_ASKPASS_NODE", "")
	if got, _ := editorSettings(); got.command != "code" {
		t.Fatal(got)
	}
	t.Setenv("EDITOR", "editor")
	if got, _ := editorSettings(); got.command != "editor" {
		t.Fatal(got)
	}
	t.Setenv("VISUAL", "visual")
	if got, _ := editorSettings(); got.command != "visual" {
		t.Fatal(got)
	}

	dir := filepath.Join(t.TempDir(), "editor tools")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	codeName := "code"
	if runtime.GOOS == "windows" {
		codeName += ".exe"
	}
	bin := filepath.Join(dir, codeName)
	if err := os.WriteFile(bin, nil, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	loc := Location{Path: filepath.Join(dir, "exercise.go"), Line: 8}
	for _, setting := range []string{"vscode", bin, `"` + bin + `" --profile "Go practice"`} {
		t.Setenv("CAMP_EDITOR", setting)
		open, err := Configured("").Editor.OpenFile(t.Context(), loc)
		if err != nil {
			t.Fatal(err)
		}
		want := []string{"--goto", loc.Path + ":8"}
		if setting[0] == '"' {
			want = append([]string{"--profile", "Go practice"}, want...)
		}
		cmd := open.(terminalCommand)
		if cmd.Path != bin || !slices.Equal(cmd.Args[1:], want) {
			t.Errorf("setting %q: %q", setting, cmd.Args)
		}
	}
	if _, err := editorWords(`"unfinished`); err == nil {
		t.Error("accepted an unmatched quote")
	}
	t.Setenv("CAMP_EDITOR", "no-such-editor")
	if _, err := Configured("").Editor.OpenFile(t.Context(), loc); err == nil {
		t.Error("missing editor command accepted")
	}
}

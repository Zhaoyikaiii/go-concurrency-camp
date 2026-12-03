package ide

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestMacOSZedLauncher(t *testing.T) {
	for _, key := range []string{"CAMP_EDITOR", "VISUAL", "EDITOR", "SSH_CONNECTION", "SSH_CLIENT", "SSH_TTY"} {
		t.Setenv(key, "")
	}
	t.Setenv("TERM_PROGRAM", "zed")
	home, pathDir := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PATH", pathDir)

	bundled := filepath.Join(home, "Custom Apps", "Editor.app", "Contents", "MacOS", "cli")
	t.Setenv("TEST_BUNDLED_CLI", bundled)
	if err := os.WriteFile(filepath.Join(pathDir, "osascript"), []byte("#!/bin/sh\nprintf '%s\\n' \"$TEST_BUNDLED_CLI\"\n"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(bundled), 0755); err != nil {
		t.Fatal(err)
	}
	loc := Location{Path: filepath.Join(home, "Go 练习", "exercise.go"), Line: 8, Column: 2}
	for _, bin := range []string{bundled, filepath.Join(pathDir, "zed")} {
		if err := os.WriteFile(bin, nil, 0755); err != nil {
			t.Fatal(err)
		}
		open, err := Configured("").Editor.OpenFile(t.Context(), loc)
		if err != nil {
			t.Fatal(err)
		}
		cmd := open.(terminalCommand)
		wantArgs := []string{loc.Path + ":8:2"}
		if cmd.Path != bin || !slices.Equal(cmd.Args[1:], wantArgs) {
			t.Fatalf("got %q, want %q with arguments %q", cmd.Args, bin, wantArgs)
		}
	}
}

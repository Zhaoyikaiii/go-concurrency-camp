package ide

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestMacOSZedLauncher(t *testing.T) {
	for _, key := range []string{"VISUAL", "EDITOR", "SSH_CONNECTION", "SSH_CLIENT", "SSH_TTY"} {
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
		open, err := Discover(t.Context(), home, "").Resolve("").Editor.OpenFile(t.Context(), loc)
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

func TestRegisteredEditorUsesSystemIdentity(t *testing.T) {
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	t.Setenv("TERM_PROGRAM", "")
	t.Setenv("ZED_TERM", "")
	t.Setenv("TERMINAL_EMULATOR", "")
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "")
	for _, key := range []string{"SSH_CONNECTION", "SSH_TTY", "SSH_CLIENT"} {
		t.Setenv(key, "")
	}
	const bundle = "org.example.SourceEditor"
	t.Setenv("__CFBundleIdentifier", bundle)
	script := "#!/bin/sh\nprintf '%s\\n' '[{\"id\":\"" + bundle + "\",\"name\":\"Source Editor\",\"aliases\":[]}]'\n"
	for name, body := range map[string]string{"open": "", "osascript": script} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(body), 0755); err != nil {
			t.Fatal(err)
		}
	}
	file := filepath.Join(bin, "my exercise.go")
	d := Discover(t.Context(), bin, file)
	if _, ok := d.Find("app/" + bundle); !ok || d.Resolve("").Source != "integrated terminal" {
		t.Fatalf("registered editor missing: %+v", d.Options)
	}
	open, err := d.Resolve("").Editor.OpenFile(t.Context(), Location{Path: file, Line: 2})
	if err != nil {
		t.Fatal(err)
	}
	if got := open.(terminalCommand).Args; !slices.Equal(got, []string{filepath.Join(bin, "open"), "-b", bundle, file}) {
		t.Fatalf("registered editor arguments = %q", got)
	}
}

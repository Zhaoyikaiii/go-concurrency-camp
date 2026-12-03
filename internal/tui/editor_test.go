package tui

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"concurrency.camp/internal/history"
	tea "github.com/charmbracelet/bubbletea"
)

func TestEditorPickerSavesAndResumesOpening(t *testing.T) {
	c, l := fixture(t)
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("PATHEXT", ".EXE")
	for _, key := range []string{"VISUAL", "EDITOR", "ZED_TERM", "TERM_PROGRAM", "TERMINAL_EMULATOR", "SSH_CONNECTION", "SSH_TTY", "SSH_CLIENT"} {
		t.Setenv(key, "")
	}
	for _, name := range []string{"zed", "code"} {
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0755); err != nil {
			t.Fatal(err)
		}
	}
	m := newUI(t.Context(), c, c.Root)
	m.open(l)
	if cmd := press(m, "e"); cmd != nil || m.picker == nil || !strings.Contains(m.View(), "Choose an editor") {
		t.Fatal("file open should offer a choice", m.View())
	}
	special(m, tea.KeyEsc)
	if got, err := history.EditorPreference(t.Context(), c.Root); err != nil || got != "" {
		t.Fatalf("canceled picker saved %q, %v", got, err)
	}
	press(m, "e")
	for i, opt := range m.picker.options {
		if opt.ID == "zed" {
			for range i {
				special(m, tea.KeyDown)
			}
			break
		}
	}
	if cmd := special(m, tea.KeyEnter); cmd == nil || m.picker != nil {
		t.Fatal("file open did not resume", m.View())
	}
	if got, err := history.EditorPreference(t.Context(), c.Root); err != nil || got != "zed" {
		t.Fatalf("selected editor = %q, %v", got, err)
	}
	m = newUI(t.Context(), c, c.Root)
	m.open(l)
	if cmd := press(m, "e"); cmd == nil || m.picker != nil || m.ide.EditorName != "Zed" {
		t.Fatal("new session lost saved editor", m.View())
	}
}

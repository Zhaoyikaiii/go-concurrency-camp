package tui

import (
	"context"
	"errors"
	"strings"
	"testing"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/ide"
	tea "github.com/charmbracelet/bubbletea"
)

func TestMentorCopiesThePreviewAndDeliversTheSameDraft(t *testing.T) {
	c, l := fixture(t)
	m := newUI(context.Background(), c, c.Root)
	m.open(l)
	agent := &testAgent{}
	m.loadEditor = func(context.Context, string, string) (ide.Services, error) { return m.ide, nil }
	m.ide = ide.Services{Agent: agent, EditorName: "Zed", Source: "集成终端"}
	var copied string
	m.copyPrompt = func(_ context.Context, prompt string) (string, error) {
		copied = prompt
		return "已复制提示词", nil
	}
	if cmd := press(m, "a"); cmd != nil || m.mentor == nil || agent.draft.LessonID != "" {
		t.Fatal("opening the mentor page should only preview the draft")
	}
	press(m, "e")
	press(m, "a 和 c 的作用？")
	special(m, tea.KeyEnter)
	preview := m.mentor.draft.Prompt()
	m.Update(press(m, "c")())
	if copied != preview || !strings.Contains(copied, "a 和 c 的作用？") || !strings.Contains(copied, "TestTwoSequences") || agent.draft.LessonID != "" {
		t.Fatal("copy did not use the preview or unexpectedly opened the IDE")
	}
	m.Update(press(m, "a")())
	if agent.draft.Prompt() != copied || !strings.Contains(m.message, "draft") {
		t.Fatal("dispatched draft differs from the clipboard", m.message)
	}
	special(m, tea.KeyEsc)
	if m.mentor != nil || m.lesson == nil || m.tab != 0 {
		t.Fatal("Escape did not return to the starting lesson tab")
	}
	special(m, tea.KeyTab)
	special(m, tea.KeyTab)
	if !strings.Contains(m.View(), "Copy prompt") {
		t.Fatal("missing copy shortcut on the teaching tab", m.View())
	}
	m.Update(press(m, "c")())
	if m.mentor == nil || copied != m.mentor.draft.Prompt() {
		t.Fatal("teaching tab did not copy its preview")
	}
}

type tutorFileOpener struct{ path string }

func (f *tutorFileOpener) OpenFile(_ context.Context, loc ide.Location) (ide.Command, error) {
	f.path = loc.Path
	return nil, errors.New("test launcher unavailable")
}

func TestMentorFileTargetAndUnidentifiedTerminal(t *testing.T) {
	c, l := fixture(t)
	m := newUI(context.Background(), c, c.Root)
	m.open(l)
	files := &tutorFileOpener{}
	m.loadEditor = func(context.Context, string, string) (ide.Services, error) { return m.ide, nil }
	m.ide = ide.Services{EditorName: "GoLand", Source: "saved preference", MentorEditor: files}
	press(m, "a")
	if view := m.View(); !strings.Contains(view, "GoLand") || strings.Contains(view, "Zed") {
		t.Fatal(view)
	}
	press(m, "a")
	if files.path != camp.AnswerPath(c.Root, l) || m.message != "test launcher unavailable" {
		t.Fatal("file handoff did not use the mentor editor", files.path, m.message)
	}
	m.ide = ide.Services{}
	press(m, "a")
	if !strings.Contains(m.message, "config editor") || !strings.Contains(m.View(), "Copy prompt") {
		t.Fatal(m.View())
	}
	m.copyPrompt = func(context.Context, string) (string, error) {
		return "已复制提示词", errors.New("clipboard unavailable")
	}
	m.Update(press(m, "c")())
	if m.message != "clipboard unavailable" || m.mentor == nil {
		t.Fatal("clipboard failure should leave the draft available", m.message)
	}
}

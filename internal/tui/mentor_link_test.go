package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestMCPFocusAndRepliesFollowOriginalQuestion(t *testing.T) {
	catalog, first := fixture(t)
	second := copyLesson(t, catalog.Root, "l1-02")
	catalog.Lessons = append(catalog.Lessons, second)
	model := newUI(t.Context(), catalog, catalog.Root)
	disconnect, err := model.connectMentor()
	if err != nil {
		t.Fatal(err)
	}
	defer disconnect()
	store := model.link.store
	model.open(first)
	press(model, "h")
	press(model, "a")
	press(model, "e")
	press(model, "Could the workers overlap?")
	special(model, tea.KeyEnter)
	turn := model.link.current
	if turn.HintLevel != 1 || turn.Question != "Could the workers overlap?" || !strings.Contains(model.View(), "MCP question #") {
		t.Fatal(turn, model.View())
	}
	special(model, tea.KeyEsc)
	special(model, tea.KeyEsc)
	if active, err := store.Active(t.Context(), model.link.session, ""); err != nil || len(active) != 0 {
		t.Fatal("catalog still advertises old lesson", active, err)
	}
	model.open(second)
	if err := store.Reply(t.Context(), turn.ID, "Watch the first callback."); err != nil {
		t.Fatal(err)
	}
	model.Update(model.pollMentor()())
	if len(model.history[second.ID]) != 0 {
		t.Fatal("reply appeared on the wrong lesson")
	}
	model.open(first)
	model.Update(model.pollMentor()())
	model.tab = 2
	if !strings.Contains(model.View(), "Watch the first callback.") {
		t.Fatal(model.View())
	}
	press(model, "a")
	if err := store.Reply(t.Context(), model.link.current.ID, "Try another run."); err != nil {
		t.Fatal(err)
	}
	model.Update(model.pollMentor()())
	if model.mentor != nil || !strings.Contains(model.View(), "Try another run.") || len(model.history[first.ID]) != 4 {
		t.Fatal(model.View())
	}
}

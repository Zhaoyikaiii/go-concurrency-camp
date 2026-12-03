package tui

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/ide"
	tea "github.com/charmbracelet/bubbletea"
)

func historyFixture(t *testing.T, saves int) (*ui, string) {
	t.Helper()
	c, l := fixture(t)
	m := newUI(t.Context(), c, c.Root)
	m.open(l)
	path, err := camp.EnsureAnswer(m.ctx, c.Root, l)
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= saves; i++ {
		writeFile(t, path, fmt.Sprintf("answer %d", i))
		if _, err := camp.SaveAnswer(m.ctx, c.Root, l); err != nil {
			t.Fatal(err)
		}
	}
	m.Update(tea.WindowSizeMsg{Width: 90, Height: 10}) // two visible versions per page
	press(m, "l")
	if m.versions == nil || len(m.versions.rows) != saves+1 {
		t.Fatal(m.View())
	}
	return m, path
}

func clickHistory(m *ui, x, y int) {
	m.Update(tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
}

type historyEditor struct {
	ide.FileOpener
	opened ide.Location
}

func (e *historyEditor) OpenFile(ctx context.Context, loc ide.Location) (ide.Command, error) {
	e.opened = loc
	return e.FileOpener.OpenFile(ctx, loc)
}

func TestHistoryRestoresClickedVersionFromSecondPage(t *testing.T) {
	t.Setenv("VISUAL", os.Args[0])
	t.Setenv("TERM_PROGRAM", "")
	t.Setenv("ZED_TERM", "")
	t.Setenv("TERMINAL_EMULATOR", "")
	m, path := historyFixture(t, 4)
	special(m, tea.KeyPgDown)
	clickHistory(m, 1, lessonHeaderRows+1)
	clickHistory(m, 1, lessonHeaderRows-1)       // header
	clickHistory(m, 1, lessonHeaderRows+2)       // beyond the last displayed row
	clickHistory(m, m.width-2, lessonHeaderRows) // whitespace after another row's text
	if m.versions.index != 3 {
		t.Fatal("click must select the second visible row", m.View())
	}
	id := m.versions.rows[3].ID
	press(m, "r")
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "answer 1" || !strings.Contains(m.message, fmt.Sprintf("Restored #%d", id)) {
		t.Fatalf("restored %q: %v (%s)", got, err, m.message)
	}
	count := len(m.versions.rows)
	press(m, "r")
	rows, err := camp.Revisions(m.ctx, m.catalog.Root, m.lesson.ID)
	if err != nil || len(rows) != count || !strings.Contains(m.message, "already matches") {
		t.Fatal("same source should report no change", m.message, err)
	}
	editor := &historyEditor{FileOpener: m.ide.Editor}
	m.loadEditor = func(context.Context, string, string) (ide.Services, error) { return m.ide, nil }
	m.ide.Editor = editor
	if cmd := press(m, "e"); cmd == nil || editor.opened != (ide.Location{Path: path}) {
		t.Fatalf("history e opened %#v (%s)", editor.opened, m.message)
	}
}

func TestHistoryDeletesPreviewedVersionAndKeepsWorkingAnswer(t *testing.T) {
	m, path := historyFixture(t, 2)
	special(m, tea.KeyPgDown)
	clickHistory(m, 1, lessonHeaderRows+1) // incomplete last page
	if m.versions.index != 2 {
		t.Fatal("click below the last row changed selection", m.View())
	}
	special(m, tea.KeyHome)
	clickHistory(m, 1, lessonHeaderRows+1)
	target := m.versions.rows[1].ID
	neighbor := m.versions.rows[2].ID
	special(m, tea.KeyEnter)
	clickHistory(m, 1, lessonHeaderRows)
	press(m, "d")
	if m.reader != nil || len(m.versions.rows) != 2 || m.versions.index != 1 || m.versions.rows[1].ID != neighbor {
		t.Fatal("after deleting an entry, select its neighbor", m.View())
	}
	if _, err := camp.GetRevision(m.ctx, m.catalog.Root, m.lesson.ID, target); err == nil {
		t.Fatal("previewed version still exists")
	}
	press(m, "d")
	if len(m.versions.rows) != 1 || m.versions.index != 0 {
		t.Fatal("after deleting the last row, select the preceding row", m.View())
	}
	press(m, "d")
	press(m, "d")
	if len(m.versions.rows) != 0 || !strings.Contains(m.View(), "No revisions yet") {
		t.Fatal("invalid empty history", m.View())
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "answer 2" {
		t.Fatalf("deleting history changed the working file: %q, %v", got, err)
	}
}

func TestInitialAnswerShortcut(t *testing.T) {
	for _, view := range []string{"lesson", "history", "preview", "empty history"} {
		t.Run(view, func(t *testing.T) {
			m, path := historyFixture(t, 1)
			switch view {
			case "lesson":
				special(m, tea.KeyEsc)
			case "preview":
				special(m, tea.KeyEnter)
			case "empty history":
				press(m, "d")
				press(m, "d")
			}
			if !strings.Contains(camp.Plain(m.View()), "i Reset to starter") {
				t.Fatal("missing shortcut", m.View())
			}
			starter, err := os.ReadFile(filepath.Join(m.lesson.Dir, m.lesson.AnswerFile()))
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, path, "edited draft")
			press(m, "i")
			got, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(got, starter) || !strings.Contains(m.message, "Restored the starter answer") {
				t.Fatalf("initial answer after i: %q, %v (%s)", got, err, m.message)
			}
			if (view == "lesson") != (m.versions == nil) || m.reader != nil {
				t.Fatal("unexpected view after reset", m.View())
			}
			press(m, "i")
			if !strings.Contains(m.message, "already matches the starter") {
				t.Fatal("repeated reset feedback", m.message)
			}
			rows, err := camp.Revisions(m.ctx, m.catalog.Root, m.lesson.ID)
			if err != nil || len(rows) < 2 || rows[1].Kind != "before-restore" {
				t.Fatal("expected a single restore and its backup", rows, err)
			}
			backup, err := camp.GetRevision(m.ctx, m.catalog.Root, m.lesson.ID, rows[1].ID)
			if err != nil || string(backup.Source) != "edited draft" {
				t.Fatal("lost working draft", err)
			}
		})
	}
}

func TestReadOnlyPanelAndQuestionDoNotResetAnswer(t *testing.T) {
	t.Setenv("CAMP_AI_MODEL", "")
	m, path := historyFixture(t, 1)
	special(m, tea.KeyEsc)
	press(m, "o")
	press(m, "i")
	special(m, tea.KeyEsc)
	press(m, "a")
	press(m, "e")
	for _, key := range []string{"i", "l", "r", "d"} {
		press(m, key)
	}
	if m.input != "ilrd" {
		t.Fatal("question input lost shortcut letters", m.View())
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "answer 1" {
		t.Fatal("i changed the answer outside its shortcut context", err)
	}
}

func TestUppercaseHistoryShortcutsStillWork(t *testing.T) {
	m, path := historyFixture(t, 1)
	special(m, tea.KeyEsc)
	press(m, "H")
	if m.versions == nil {
		t.Fatal("H did not open history")
	}
	writeFile(t, path, "changed draft")
	press(m, "R")
	if got, err := os.ReadFile(path); err != nil || string(got) != "answer 1" {
		t.Fatal("R did not restore the selected answer", err)
	}
	id := m.versions.rows[m.versions.index].ID
	press(m, "D")
	if _, err := camp.GetRevision(m.ctx, m.catalog.Root, m.lesson.ID, id); err == nil {
		t.Fatal("D did not delete the selected record")
	}
	press(m, "I")
	if !strings.Contains(m.message, "Restored the starter answer") {
		t.Fatal("I did not restore the initial answer", m.message)
	}
}

package tui

import (
	"context"
	"fmt"
	"os"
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
	press(m, "H")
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
	t.Setenv("CAMP_EDITOR", os.Args[0])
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
	press(m, "R")
	clickHistory(m, 1, lessonHeaderRows)
	if m.versions.confirm.id != id || !strings.Contains(m.View(), "先保存 IDE") {
		t.Fatal("confirmation lost the target or the editor warning", m.View())
	}
	press(m, "y")
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "answer 1" || !strings.Contains(m.message, fmt.Sprintf("从 #%d 恢复", id)) {
		t.Fatalf("restored %q: %v (%s)", got, err, m.message)
	}
	count := len(m.versions.rows)
	press(m, "R")
	press(m, "y")
	rows, err := camp.Revisions(m.ctx, m.catalog.Root, m.lesson.ID)
	if err != nil || len(rows) != count || !strings.Contains(m.message, "相同") {
		t.Fatal("same source should report no change", m.message, err)
	}
	editor := &historyEditor{FileOpener: m.ide.Editor}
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
	press(m, "D")
	if m.reader == nil || !strings.Contains(m.View(), fmt.Sprintf("删除 #%d", target)) {
		t.Fatal("preview and confirmation differ", m.View())
	}
	special(m, tea.KeyEsc)
	if _, err := camp.GetRevision(m.ctx, m.catalog.Root, m.lesson.ID, target); err != nil || m.reader == nil {
		t.Fatal("cancel removed the version or closed its preview", err)
	}
	press(m, "D")
	press(m, "y")
	if m.reader != nil || len(m.versions.rows) != 2 || m.versions.index != 1 || m.versions.rows[1].ID != neighbor {
		t.Fatal("after deleting an entry, select its neighbor", m.View())
	}
	if _, err := camp.GetRevision(m.ctx, m.catalog.Root, m.lesson.ID, target); err == nil {
		t.Fatal("previewed version still exists")
	}
	press(m, "D")
	press(m, "y")
	if len(m.versions.rows) != 1 || m.versions.index != 0 {
		t.Fatal("after deleting the last row, select the preceding row", m.View())
	}
	press(m, "D")
	press(m, "y")
	press(m, "D")
	press(m, "y")
	if len(m.versions.rows) != 0 || !strings.Contains(m.View(), "还没有答题记录") {
		t.Fatal("invalid empty history", m.View())
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "answer 2" {
		t.Fatalf("deleting history changed the working file: %q, %v", got, err)
	}
}

package tui

import (
	"strings"
	"sync"
	"testing"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/i18n"
	tea "github.com/charmbracelet/bubbletea"
)

func TestCatalogContinuesLastOpenedExercise(t *testing.T) {
	c, first := fixture(t)
	second := copyLesson(t, c.Root, "l1-02")
	third := copyLesson(t, c.Root, "l2-01")
	c.Lessons = []camp.Lesson{first, second, third}
	session := func() (*ui, func()) {
		t.Helper()
		m := newUI(t.Context(), c, c.Root)
		disconnect, err := m.connectMentor()
		if err != nil {
			t.Fatal(err)
		}
		closeSession := sync.OnceFunc(disconnect)
		t.Cleanup(closeSession)
		return m, closeSession
	}

	m, closeSession := session()
	press(m, "c")
	if m.lesson != nil || m.message == "" || !strings.Contains(camp.Plain(m.View()), m.message) {
		t.Fatal("empty history should leave a visible message in the catalog")
	}
	special(m, tea.KeyEnter)
	press(m, "n")
	special(m, tea.KeyEsc)
	press(m, "1")
	press(m, "c")
	if m.lesson == nil || m.lesson.ID != second.ID || m.index != 1 || m.tab != 0 || m.level != 1 || len(m.rows) != 2 {
		t.Fatalf("failed to resume in the filtered catalog: %s", m.View())
	}
	special(m, tea.KeyEsc)
	closeSession()

	m, _ = session()
	language := i18n.Current()
	t.Cleanup(func() {
		if err := i18n.Set(c.Root, language); err != nil {
			t.Error(err)
		}
	})
	press(m, "L")
	localized, err := m.catalog.Find(second.ID)
	if err != nil || localized.Title == second.Title {
		t.Fatal("fixture did not switch languages", err)
	}
	press(m, "2")
	press(m, "/")
	press(m, third.ID)
	special(m, tea.KeyEnter)
	press(m, "c")
	if m.lesson == nil || m.lesson.ID != second.ID || m.lesson.Title != localized.Title ||
		m.query != "" || m.level != 0 || m.index != 1 || m.rows[m.index].ID != second.ID {
		t.Fatalf("failed to resume using the current catalog: %s", m.View())
	}
	press(m, "n")
	if m.lesson.ID != third.ID {
		t.Fatal("navigation did not follow the resumed lesson")
	}
}

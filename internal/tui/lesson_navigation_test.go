package tui

import (
	"testing"

	"concurrency.camp/internal/camp"
	tea "github.com/charmbracelet/bubbletea"
)

func TestAdjacentLessonShortcuts(t *testing.T) {
	c, first := fixture(t)
	hidden := copyLesson(t, c.Root, "l2-01")
	last := copyLesson(t, c.Root, "l1-02")
	c.Lessons = []camp.Lesson{first, hidden, last}
	m := newUI(t.Context(), c, c.Root)
	press(m, "1")
	wantLesson := func(t *testing.T, l camp.Lesson, index int) {
		t.Helper()
		if m.lesson == nil || m.lesson.ID != l.ID || m.index != index || m.tab != 0 {
			t.Fatalf("want brief for %s at %d, got lesson %v at %d on tab %d", l.ID, index, m.lesson, m.index, m.tab)
		}
	}
	m.open(last)
	press(m, "N")
	wantLesson(t, first, 0)
	press(m, "N")
	wantLesson(t, first, 0)

	for _, tc := range []struct {
		state string
		tab   int
	}{
		{"new", 0}, {"red", 1}, {"changed", 1}, {"blocked", 1}, {"green", 2},
	} {
		t.Run(tc.state, func(t *testing.T) {
			m.open(first)
			m.tab = tc.tab
			m.selectResult(camp.Result{State: tc.state})
			press(m, "n")
			wantLesson(t, last, 1)
			press(m, "n")
			wantLesson(t, last, 1)
			press(m, "N")
			wantLesson(t, first, 0)
		})
	}

	press(m, "n")
	special(m, tea.KeyEsc)
	if m.lesson != nil || m.index != 1 || m.rows[m.index].ID != last.ID {
		t.Fatal("catalog lost the lesson selected by the shortcut")
	}
}

package tui

import (
	"context"
	"path/filepath"
	"testing"

	"concurrency.camp/internal/camp"
	tea "github.com/charmbracelet/bubbletea"
)

type navigationPack struct{ textPack }

func (p navigationPack) Format() camp.ExerciseFormat {
	format := p.textPack.Format()
	format.Race = true
	return format
}

func (navigationPack) Discover(root, _ string) ([]camp.Lesson, error) {
	return []camp.Lesson{
		{ID: "FIRST", Tier: 1, Dir: root},
		{ID: "HIDDEN", Tier: 2, Dir: root},
		{ID: "LAST", Tier: 1, Dir: root},
	}, nil
}

type navigationSubmission string

func (navigationPack) Prepare(_ string, _ camp.Lesson, source []byte) (camp.Assessment, error) {
	return navigationSubmission(source), nil
}

func (s navigationSubmission) Digest() string { return string(s) }

func (s navigationSubmission) Run(context.Context, bool) (camp.Result, error) {
	if s == "pass" {
		return camp.Result{State: "green"}, nil
	}
	return camp.Result{State: "red"}, nil
}

func TestAdjacentLessonShortcuts(t *testing.T) {
	registry, err := camp.NewRegistry(navigationPack{})
	if err != nil {
		t.Fatal(err)
	}
	c, err := registry.Load(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	first, last := c.Lessons[0], c.Lessons[2]
	writeFile(t, filepath.Join(c.Root, first.AnswerFile()), "pass")
	pass := func(lesson camp.Lesson, race bool) {
		t.Helper()
		if r, err := camp.Run(t.Context(), c.Root, lesson, race); err != nil || r.State != "green" {
			t.Fatalf("grade %s: %v, %v", lesson.ID, r, err)
		}
	}
	pass(first, true)
	m := newUI(t.Context(), c, c.Root)
	press(m, "1")
	wantLesson := func(l camp.Lesson, index int) {
		t.Helper()
		if m.lesson == nil || m.lesson.ID != l.ID || m.index != index {
			t.Fatalf("want %s at %d, got lesson %v at %d", l.ID, index, m.lesson, m.index)
		}
	}
	m.open(last) // Direct entry starts with the catalog cursor on the first row.
	press(m, "N")
	wantLesson(first, 0)
	press(m, "N")
	wantLesson(first, 0)

	press(m, "[") // Only the race run has passed.
	press(m, "n")
	wantLesson(first, 0)
	press(m, "]")
	answer := camp.AnswerPath(c.Root, first)
	writeFile(t, answer, "edited after passing")
	press(m, "n")
	wantLesson(first, 0)
	writeFile(t, answer, "pass")
	press(m, "n")
	wantLesson(last, 1)
	if m.tab != 0 {
		t.Fatal("next lesson did not open its brief")
	}
	press(m, "N")
	wantLesson(first, 0)
	press(m, "[")
	pass(first, false) // The CLI grades the selected mode while the TUI still shows it as unrun.
	press(m, "n")
	wantLesson(last, 1)
	pass(last, false)
	press(m, "[") // A passing final lesson must not wrap.
	press(m, "n")
	wantLesson(last, 1)
	special(m, tea.KeyEsc)
	if m.lesson != nil || m.index != 1 || m.rows[m.index].ID != last.ID {
		t.Fatal("catalog lost the lesson selected by the shortcut")
	}
}

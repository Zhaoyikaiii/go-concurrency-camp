package tui

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/ide"
	tea "github.com/charmbracelet/bubbletea"
)

// This test pack uses a text answer, no race mode, and a single hint.
type textPack struct{}

func (textPack) Format() camp.ExerciseFormat {
	return camp.ExerciseFormat{ID: "text/v1", Brief: "question.md", Answer: "answer.txt", Test: "criteria.txt"}
}
func (textPack) MatchesRoot(string) bool { return true }
func (textPack) Discover(root, _ string) ([]camp.Lesson, error) {
	return []camp.Lesson{{ID: "TEXT", Title: "文本练习", Dir: root, Hints: []string{"查看样例"}}}, nil
}
func (textPack) VerifyReference(l camp.Lesson, name string) ([]byte, error) {
	return os.ReadFile(filepath.Join(l.Dir, name))
}
func (textPack) Prepare(string, camp.Lesson, []byte) (camp.Assessment, error) {
	return nil, errors.New("unexpected test run")
}

func TestLessonControlsUseProviderCapabilities(t *testing.T) {
	registry, err := camp.NewRegistry(textPack{})
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	catalog, err := registry.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	lesson := catalog.Lessons[0]
	writeFile(t, filepath.Join(root, lesson.AnswerFile()), "answer")
	writeFile(t, filepath.Join(root, lesson.TestFile()), "Acceptance criteria")
	m := newUI(context.Background(), catalog, root)
	m.open(lesson)
	if view := m.View(); !strings.Contains(view, "answer.txt") || strings.Contains(view, "Race") {
		t.Fatal(view)
	}
	if cmd := press(m, "r"); cmd != nil {
		t.Fatal("unsupported race mode started")
	}
	press(m, "v")
	if m.reader == nil || m.reader.text != "Acceptance criteria" {
		t.Fatal("wrong format for test viewer", m.message)
	}
	special(m, tea.KeyEsc)
	press(m, "h")
	press(m, "h")
	if m.hints[lesson.ID] != 1 || !strings.Contains(m.message, "1/1") {
		t.Fatal("wrong hint count", m.message)
	}
	m.selectResult(camp.Result{State: "red", Output: "answer.txt:4:2: invalid"})
	if m.failure != (ide.Location{Path: camp.AnswerPath(root, lesson), Line: 4, Column: 2}) {
		t.Fatal("text diagnostic lost its position", m.failure)
	}
	lesson.Hints = nil
	m.open(lesson)
	press(m, "h")
	if !strings.Contains(m.View(), "no offline hints") {
		t.Fatal(m.View())
	}
}

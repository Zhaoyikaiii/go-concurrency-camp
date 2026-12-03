package tui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/ide"
	tea "github.com/charmbracelet/bubbletea"
)

func TestGoDiagnosticsUseTheLessonDirectory(t *testing.T) {
	_, l := fixture(t)
	file := filepath.Join(l.Dir, "exercise.go")
	testFile := filepath.Join(l.Dir, "exercise_test.go")
	parentFile := filepath.Join(filepath.Dir(l.Dir), "exercise.go")
	writeFile(t, parentFile, "package other")
	for _, tc := range []struct {
		log  string
		want ide.Location
	}{
		{"    exercise_test.go:17: mismatch", ide.Location{Path: testFile, Line: 17, Column: 0}},
		{"# build\n./exercise.go:5:9: undefined: n", ide.Location{Path: file, Line: 5, Column: 9}},
		{"panic\n\t" + file + ":8 +0x123\n", ide.Location{Path: file, Line: 8, Column: 0}},
		{"\x1b[31m" + testFile + ":15\x1b[0m", ide.Location{Path: testFile, Line: 15, Column: 0}},
		{parentFile + ":2\n../exercise.go:3\nmissing.go:7\n./exercise.go:9", ide.Location{Path: file, Line: 9, Column: 0}},
		{"skip\nexercise.go:0\nexercise.go:999999999999999999999999", ide.Location{}},
	} {
		if got := firstLessonLocation(l, tc.log); got != tc.want {
			t.Errorf("%q: got %#v, want %#v", tc.log, got, tc.want)
		}
	}
	loc := ide.Location{Path: file, Line: 5, Column: 9}
	if got := displayLocation(loc, l.Dir); got != "."+string(os.PathSeparator)+"exercise.go:5:9" {
		t.Fatalf("nested launch path %q", got)
	}
}

func TestTUILinksRespectScrollingAndSelectedRun(t *testing.T) {
	c, l := fixture(t)
	t.Setenv("VISUAL", os.Args[0])
	t.Setenv("TERM_PROGRAM", "")
	t.Setenv("ZED_TERM", "")
	t.Setenv("TERMINAL_EMULATOR", "")
	m := newUI(context.Background(), c, c.Root)
	m.open(l)
	if m.Init() == nil {
		t.Fatal("lesson started without mouse reporting")
	}
	for i, f := range lessonFiles(*m.lesson) {
		loc := m.fileRows()[i].loc
		if !strings.Contains(m.View(), f.name) {
			t.Fatal(m.View())
		}
		cmd := press(m, f.key)
		if f.key == "e" {
			if loc.Path != camp.AnswerPath(c.Root, l) || cmd == nil || m.reader != nil {
				t.Fatalf("e did not open the working answer: %#v, %s", loc, m.message)
			}
		} else {
			if loc.Path != filepath.Join(l.Dir, f.name) || cmd != nil || m.reader == nil || !strings.Contains(m.View(), "read-only") {
				t.Fatalf("key %s did not show a read-only file: %s", f.key, m.View())
			}
			special(m, tea.KeyEsc)
		}
	}
	click := tea.MouseMsg{X: 1, Y: lessonHeaderRows + 1, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress}
	if m.mouse(click) == nil {
		t.Fatal("missing click on implementation")
	}
	click.Ctrl = true
	if m.mouse(click) != nil {
		t.Fatal("consumed terminal's modified click")
	}
	click.Ctrl = false
	m.Update(tea.WindowSizeMsg{Width: 24, Height: 9})
	m.mouse(tea.MouseMsg{Button: tea.MouseButtonWheelDown})
	if m.scroll == 0 {
		t.Fatal("scroll wheel did not move the lesson")
	}
	click.Y = lessonHeaderRows
	if cmd := m.mouse(click); cmd == nil && m.reader == nil {
		t.Fatal("wrapped file row should open", m.message)
	}
	if m.reader != nil {
		special(m, tea.KeyEsc)
	}
	m.scroll = m.maxScroll()
	if m.mouse(click) != nil {
		t.Fatal("clicked ordinary goal text after scrolling")
	}

	for _, r := range []camp.Result{
		{State: "red", Digest: "old submission", Output: "exercise_test.go:12: mismatch", At: time.Now()},
		{State: "red", Digest: "old submission", Output: "./exercise.go:7:3: undefined", Race: true, At: time.Now()},
	} {
		writeLegacyResult(t, c.Root, l, r)
	}
	for _, tc := range []struct {
		key  string
		want ide.Location
	}{
		{"[", ide.Location{Path: filepath.Join(l.Dir, "exercise_test.go"), Line: 12, Column: 0}},
		{"]", ide.Location{Path: camp.AnswerPath(c.Root, l), Line: 7, Column: 3}},
	} {
		press(m, tc.key)
		if m.failure != tc.want || m.fileRows()[0].loc != tc.want {
			t.Fatalf("%s selected %#v", tc.key, m.failure)
		}
		for _, open := range []func() tea.Cmd{func() tea.Cmd { return press(m, "f") }, func() tea.Cmd { return m.mouse(click) }} {
			cmd := open()
			if tc.key == "[" {
				if cmd != nil || m.reader == nil || !strings.Contains(m.reader.title, "exercise_test.go:12") {
					t.Fatal("test diagnostic launched an editor or lost its line number")
				}
				special(m, tea.KeyEsc)
			} else if cmd == nil || m.reader != nil {
				t.Fatal("answer diagnostic did not launch an editor", m.message)
			}
		}
	}
	m.selectResult(camp.Result{State: "green"})
	if m.failure.Path != "" || len(m.fileRows()) != 0 || press(m, "f") != nil {
		t.Fatal("green run kept a stale failure link")
	}
}

func TestTamperedTestIsRejectedByTheReadonlyViewer(t *testing.T) {
	c, l := fixture(t)
	m := newUI(context.Background(), c, c.Root)
	m.open(l)
	writeFile(t, filepath.Join(l.Dir, l.TestFile()), "package exercise\n")
	if cmd := press(m, "v"); cmd != nil || m.reader != nil || !strings.Contains(m.message, l.TestFile()) {
		t.Fatalf("modified test opened or missing verification error: %s", m.message)
	}
}

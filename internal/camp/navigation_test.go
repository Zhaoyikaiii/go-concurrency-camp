package camp

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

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
		want fileLocation
	}{
		{"    exercise_test.go:17: mismatch", fileLocation{testFile, 17, 0}},
		{"# build\n./exercise.go:5:9: undefined: n", fileLocation{file, 5, 9}},
		{"panic\n\t" + file + ":8 +0x123\n", fileLocation{file, 8, 0}},
		{"\x1b[31m" + testFile + ":15\x1b[0m", fileLocation{testFile, 15, 0}},
		{parentFile + ":2\n../exercise.go:3\nmissing.go:7\n./exercise.go:9", fileLocation{file, 9, 0}},
		{"skip\nexercise.go:0\nexercise.go:999999999999999999999999", fileLocation{}},
	} {
		if got := firstLessonLocation(l, tc.log); got != tc.want {
			t.Errorf("%q: got %#v, want %#v", tc.log, got, tc.want)
		}
	}
	loc := fileLocation{file, 5, 9}
	if got := loc.display(l.Dir); got != "."+string(os.PathSeparator)+"exercise.go:5:9" {
		t.Fatalf("nested launch path %q", got)
	}
}

func TestTUILinksRespectScrollingAndSelectedRun(t *testing.T) {
	c, l := fixture(t)
	t.Setenv("CAMP_EDITOR", os.Args[0])
	m := newUI(context.Background(), c, c.Root)
	m.open(l)
	if m.Init() == nil {
		t.Fatal("lesson started without mouse reporting")
	}
	for i, f := range lessonFiles {
		rel := filepath.Join("practice", "l1-01", f.name)
		if !strings.Contains(m.View(), rel) || m.fileRows()[i].loc.path != filepath.Join(l.Dir, f.name) {
			t.Fatal(m.View())
		}
		if cmd := press(m, f.key); cmd == nil {
			t.Errorf("key %s did not open its file", f.key)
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
	if m.mouse(click) == nil {
		t.Fatal("wrapped file row should open")
	}
	m.scroll = m.maxScroll()
	if m.mouse(click) != nil {
		t.Fatal("clicked ordinary goal text after scrolling")
	}

	digest, err := fingerprint(l)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range []Result{
		{State: "red", Digest: digest, Output: "exercise_test.go:12: mismatch", At: time.Now()},
		{State: "red", Digest: digest, Output: "./exercise.go:7:3: undefined", Race: true, At: time.Now()},
	} {
		if err := save(c.Root, l, r); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		key  string
		want fileLocation
	}{
		{"[", fileLocation{filepath.Join(l.Dir, "exercise_test.go"), 12, 0}},
		{"]", fileLocation{filepath.Join(l.Dir, "exercise.go"), 7, 3}},
	} {
		press(m, tc.key)
		if m.failure != tc.want || m.fileRows()[0].loc != tc.want || press(m, "f") == nil || m.mouse(click) == nil {
			t.Fatalf("%s selected %#v", tc.key, m.failure)
		}
	}
	m.selectResult(Result{State: "green"})
	if m.failure.path != "" || len(m.fileRows()) != 0 || press(m, "f") != nil {
		t.Fatal("green run kept a stale failure link")
	}
}

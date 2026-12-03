package tui

import (
	"context"
	"strings"
	"testing"
	"time"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/ide"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func TestTestActivityEndsOnCancelAndIgnoresOldTicks(t *testing.T) {
	c, l := fixture(t)
	m := newUI(t.Context(), c, c.Root)
	m.open(l)
	m.last = camp.Result{Output: "previous diagnostic", At: time.Now(), State: "red"}
	m.failure = ide.Location{Path: "previous.go"}
	press(m, "r")
	first := m.activity
	before := first.spinner()
	tick := testTick{run: first, at: first.start.Add(9 * frameDuration)}
	if _, cmd := m.Update(tick); cmd == nil || first.spinner() == before {
		t.Fatal("active test did not advance its spinner")
	}
	view := m.View()
	if !strings.Contains(view, "Race check running") || !strings.Contains(view, "Elapsed: 1 s") || strings.Contains(view, "previous") {
		t.Fatal(view)
	}
	special(m, tea.KeyEsc)
	if !strings.Contains(m.View(), "Canceling") {
		t.Fatal(m.View())
	}
	m.Update(runDone{err: context.Canceled})
	if _, cmd := m.Update(tick); cmd != nil || m.activity != nil || !strings.Contains(m.View(), "Test run canceled") {
		t.Fatal(m.View())
	}
	press(m, "t")
	defer m.cancel()
	if _, cmd := m.Update(tick); cmd != nil || m.activity.elapsed != 0 {
		t.Fatal("old tick advanced a new run")
	}
}

func TestResultsRemainReadableWithoutColor(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	c, l := fixture(t)
	m := newUI(t.Context(), c, c.Root)
	m.open(l)
	m.tab = 1
	m.selectResult(camp.Result{
		State: "changed", At: time.Now(), Output: "\x1b[31mexample output\x1b[0m",
		Cases: []camp.Case{{Name: "A", State: "pass"}, {Name: "B", State: "fail"}, {Name: "C", State: "skip"}, {Name: "D", State: "interrupted"}},
	})
	view := m.View()
	for _, want := range []string{"↻ Modified", "last test run", "1/4 passed", "✓ Passed", "× Failed", "– Skipped", "! Interrupted", "example output"} {
		if !strings.Contains(view, want) {
			t.Fatalf("missing %q in\n%s", want, view)
		}
	}
	if strings.Contains(view, "\x1b") {
		t.Fatal("plain view contains terminal escapes")
	}
	m.color = true
	if ansi.Strip(m.View()) != view || strings.Contains(m.View(), "\x1b[31mexample output") {
		t.Fatal("color changed layout or admitted terminal controls from the test log")
	}
}

func TestCatalogKeepsStatusColumnsOnSmallScreens(t *testing.T) {
	l := camp.Lesson{ID: "L1-01", Title: strings.Repeat("计数器", 40)}
	m := &ui{rows: []camp.Lesson{l}, progress: map[string][2]string{l.ID: {"green", "red"}}}
	for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 24, Height: 9}, {Width: 12, Height: 8}} {
		m.Update(size)
		rows := strings.Split(m.View(), "\n")
		if len(rows) != size.Height || !strings.Contains(rows[3], "✓") || !strings.Contains(rows[3], "×") {
			t.Fatal(rows)
		}
		for _, line := range rows {
			if ansi.StringWidth(line) >= size.Width {
				t.Fatalf("overflow at %d columns: %q", size.Width, line)
			}
		}
	}
}

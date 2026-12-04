package tui

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/i18n"
)

func TestTestContextCopiesLogAndFileReferences(t *testing.T) {
	c, l := fixture(t)
	writeFile(t, camp.AnswerPath(c.Root, l), "package exercise\n// current working answer\n")
	m := &ui{catalog: c, lesson: &l, cwd: l.Dir}
	result := camp.Result{
		State: "changed", Race: true, At: time.Now(),
		Output: "exercise_test.go:13:7: \x1b[31mpanic: deadlock\x1b[0m\n" + strings.Repeat("\tstack frame\n", 900) + "last frame",
		Cases:  []camp.Case{{Name: "TestTwoSequences", State: "fail"}},
	}
	m.selectResult(result)
	report := m.testContext()
	for _, want := range []string{l.ID, l.Title, testMode(true), i18n.Text("test.changedNotice"), "TestTwoSequences"} {
		if !strings.Contains(report, want) {
			t.Errorf("missing %q", want)
		}
	}
	if !strings.Contains(report, camp.Plain(result.Output)) {
		t.Error("report did not preserve the full plain-text diagnostic")
	}
	for _, want := range []string{
		"practice/l1-01/" + l.BriefFile(),
		".camp/answers/l1-01/exercise.go",
		"practice/l1-01/exercise_test.go:13:7",
	} {
		if !strings.Contains(filepath.ToSlash(report), want) {
			t.Errorf("missing file reference %q", want)
		}
	}
	for _, unwanted := range []string{c.Root, l.Contract, l.Goal, "package exercise", "synctest.Test", "\x1b"} {
		if strings.Contains(report, unwanted) {
			t.Errorf("report contains %q", unwanted)
		}
	}
}

func TestTestContextLocatesOtherDiagnosticFiles(t *testing.T) {
	c, l := fixture(t)
	writeFile(t, filepath.Join(l.Dir, "benchmark_test.go"), "package exercise")
	m := &ui{catalog: c, lesson: &l, cwd: l.Dir}
	for _, tc := range []struct{ file, want string }{
		{l.AnswerFile(), ".camp/answers/l1-01/exercise.go:7:3"},
		{"benchmark_test.go", "practice/l1-01/benchmark_test.go:7:3"},
	} {
		m.selectResult(camp.Result{State: "red", At: time.Now(), Output: tc.file + ":7:3: undefined name"})
		report := m.testContext()
		if !strings.Contains(report, testMode(false)) || !strings.Contains(filepath.ToSlash(report), tc.want) {
			t.Errorf("missing standard test location %q in %q", tc.want, report)
		}
	}
}

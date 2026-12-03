package camp

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A second provider exercises the same catalog, history and grading lifecycle
// without a Go module, Go filenames or a child process.
type textFixture struct {
	expected string
}

func (textFixture) Format() ExerciseFormat {
	return ExerciseFormat{ID: "text/v1", Brief: "prompt.md", Answer: "answer.txt", Test: "expected.txt"}
}

func (textFixture) MatchesRoot(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, "prompt.md"))
	return err == nil
}

func (textFixture) Discover(root, _ string) ([]Lesson, error) {
	return []Lesson{{ID: "TEXT-01", Tier: 8, Title: "Text comparison", Dir: root}}, nil
}

func (p textFixture) VerifyReference(l Lesson, name string) ([]byte, error) {
	switch name {
	case p.Format().Brief:
		return []byte("Write the expected value."), nil
	case p.Format().Test:
		return []byte(p.expected), nil
	default:
		return nil, fmt.Errorf("unknown reference %s", name)
	}
}

func (p textFixture) Prepare(_ string, l Lesson, source []byte) (Assessment, error) {
	want, err := p.VerifyReference(l, l.TestFile())
	if err != nil {
		return nil, err
	}
	return textAssessment{answer: string(source), expected: string(want)}, nil
}

type textAssessment struct {
	answer, expected string
}

func (a textAssessment) Digest() string {
	return fmt.Sprintf("text/v1:%x:%x", sha256.Sum256([]byte(a.answer)), sha256.Sum256([]byte(a.expected)))
}

func (a textAssessment) Run(context.Context, bool) (Result, error) {
	if a.answer == a.expected {
		return Result{State: "green", Output: "exact match"}, nil
	}
	return Result{State: "red", Output: "different text"}, nil
}

func TestSecondProviderSharesGradingAndHistory(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "prompt.md"), "Write the expected value.")
	writeFile(t, filepath.Join(root, "answer.txt"), "draft")
	registry, err := NewRegistry(goProvider{}, textFixture{expected: "yes"})
	if err != nil {
		t.Fatal(err)
	}
	dir, err := registry.FindRoot(filepath.Join(root, "nested"))
	if err != nil || dir != root {
		t.Fatalf("discovery: %q %v", dir, err)
	}
	c, err := registry.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	l, err := c.Find("text-01")
	if err != nil || l.Kind != "text/v1" || l.Level() != 8 || l.SupportsRace() {
		t.Fatalf("lesson: %+v %v", l, err)
	}
	if _, err = Run(ctx, root, l, true); err == nil {
		t.Fatal("unsupported race mode accepted")
	}
	first, err := Run(ctx, root, l, false)
	if err != nil || first.State != "red" {
		t.Fatalf("initial grade: %+v %v", first, err)
	}
	answer := AnswerPath(root, l)
	if filepath.Base(answer) != "answer.txt" || answer == filepath.Join(l.Dir, l.AnswerFile()) {
		t.Fatal("wrong working path", answer)
	}
	writeFile(t, answer, "yes")
	r, err := Run(ctx, root, l, false)
	if err != nil || r.State != "green" || r.Output != "exact match" {
		t.Fatalf("submitted grade: %+v %v", r, err)
	}
	rows, err := Revisions(ctx, root, l.ID)
	if err != nil || len(rows) != 3 {
		t.Fatalf("wrong history: %+v %v", rows, err)
	}
	winning, err := GetRevision(ctx, root, l.ID, rows[0].ID)
	if err != nil || string(winning.Source) != "yes" || winning.Result.Digest != r.Digest {
		t.Fatalf("wrong snapshot: %+v %v", winning, err)
	}
	writeFile(t, answer, "edited")
	results, err := ReadResultsForCatalog(ctx, c)
	if err != nil || results[l.ID][0].State != "changed" {
		t.Fatalf("stale mark: %+v %v", results, err)
	}
	if _, err = RestoreAnswer(ctx, root, l, winning.ID); err != nil {
		t.Fatal(err)
	}
	if current := ReadResult(root, l, false); current.State != "green" {
		t.Fatalf("restore lost grade: %+v", current)
	}
	starter, err := os.ReadFile(filepath.Join(l.Dir, l.AnswerFile()))
	if err != nil || string(starter) != "draft" {
		t.Fatalf("starter changed: %q %v", starter, err)
	}
}

func TestHintsForOtherFormats(t *testing.T) {
	l := Lesson{provider: textFixture{}}
	if got := Hint(l, 1, Result{}); got == "" {
		t.Fatal("empty hint status")
	}
	l.Hints = []string{"one", "two", "three", "four"}
	got := Hint(l, 12, Result{State: "red", Output: "DATA RACE"})
	if !strings.Contains(got, "4/4") || !strings.Contains(got, "four") || strings.Contains(got, "竞态报告") {
		t.Fatalf("wrong hint: %s", got)
	}
}

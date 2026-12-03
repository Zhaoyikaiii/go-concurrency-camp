package camp

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"concurrency.camp/internal/history"
)

func TestShippedGradingManifest(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root, err := FindRoot(cwd)
	if err != nil {
		t.Fatal(err)
	}
	practice := filepath.Join(root, "practice")
	for name := range shippedGrading {
		if _, err := shippedGrading.verified(practice, name); err != nil {
			t.Fatal(err)
		}
	}
	lessons, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	emptyWorkspace := t.TempDir()
	for _, lesson := range lessons.Lessons {
		if _, err := lesson.backend().Prepare(emptyWorkspace, lesson, nil); err != nil {
			t.Fatal(err)
		}
	}
}

func TestGradingInputsRejectMutations(t *testing.T) {
	c, l := fixture(t)
	answer, err := EnsureAnswer(context.Background(), c.Root, l)
	if err != nil {
		t.Fatal(err)
	}
	testFile := filepath.Join(l.Dir, "exercise_test.go")
	original, err := os.ReadFile(testFile)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, testFile, strings.ReplaceAll(string(original), "\n", "\r\n"))
	if _, err := l.backend().Prepare(c.Root, l, nil); err != nil {
		t.Fatal("line endings changed the grade", err)
	}
	writeFile(t, testFile, "package exercise\n")
	blocked, err := Run(context.Background(), c.Root, l, false)
	if err == nil || blocked.State != "blocked" || !strings.Contains(err.Error(), "exercise_test.go") {
		t.Fatalf("altered tests accepted: %v, %v", blocked, err)
	}
	stored, found, err := history.LatestResult(context.Background(), c.Root, l.ID, false)
	if err != nil || !found || stored.State != "blocked" {
		t.Fatalf("missing integrity failure: %v %v %v", stored.State, found, err)
	}
	writeFile(t, testFile, string(original))
	for _, dir := range []string{l.Dir, filepath.Dir(answer)} {
		extra := filepath.Join(dir, "extra_test.go")
		writeFile(t, extra, "package exercise\n")
		if _, err := l.backend().Prepare(c.Root, l, nil); err == nil || !strings.Contains(err.Error(), "extra_test.go") {
			t.Fatalf("accepted new test in %s: %v", dir, err)
		}
		if err := os.Remove(extra); err != nil {
			t.Fatal(err)
		}
	}
	writeFile(t, filepath.Join(c.Root, "practice", "go.mod"), "module bogus\n")
	if _, err := l.backend().Prepare(c.Root, l, nil); err == nil || !strings.Contains(err.Error(), "go.mod") {
		t.Fatalf("accepted a modified module: %v", err)
	}
}

func TestGradingRecordsExactlyTheSubmittedSource(t *testing.T) {
	c, l := fixture(t)
	start, finish := filepath.Join(c.Root, "started"), filepath.Join(c.Root, "finish")
	test := fmt.Sprintf(`package exercise
import ("os"; "testing"; "time")
func TestNext(t *testing.T) {
    if err := os.WriteFile(%q, nil, 0600); err != nil { t.Fatal(err) }
    for { if _, err := os.Stat(%q); err == nil { break }; time.Sleep(time.Millisecond*10) }
    if Next(0) != 1 { t.Error("wrong answer") }
}`, start, finish)
	writeFile(t, filepath.Join(l.Dir, "exercise_test.go"), test)
	l = trustFixtureTests(t, l)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	answer, err := EnsureAnswer(ctx, c.Root, l)
	if err != nil {
		t.Fatal(err)
	}
	const submitted = "package exercise\nfunc Next(i int) int { return i+1 }"
	writeFile(t, answer, submitted)
	done := make(chan error, 1)
	go func() {
		r, err := Run(ctx, c.Root, l, false)
		if err == nil && r.State != "changed" {
			err = fmt.Errorf("current state %q", r.State)
		}
		done <- err
	}()
	for {
		if _, err := os.Stat(start); err == nil {
			break
		} else if !errors.Is(err, os.ErrNotExist) {
			t.Fatal(err)
		}
		select {
		case err := <-done:
			t.Fatalf("test didn't execute: %v", err)
		case <-time.After(10 * time.Millisecond):
		}
	}
	writeFile(t, answer, "package exercise\n")
	writeFile(t, finish, "")
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	rows, err := Revisions(ctx, c.Root, l.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if row.Kind != "test" {
			continue
		}
		snapshot, err := GetRevision(ctx, c.Root, l.ID, row.ID)
		if err != nil || string(snapshot.Source) != submitted || snapshot.Result == nil || snapshot.Result.State != "green" {
			t.Fatalf("wrong snapshot for passing test: %#v, %v", snapshot, err)
		}
		return
	}
	t.Fatal("missing graded attempt")
}

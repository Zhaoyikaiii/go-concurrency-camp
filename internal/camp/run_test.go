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

func TestRunRedGreenAndSeparateChangedResults(t *testing.T) {
	c, l := fixture(t)
	run := func() Result {
		t.Helper()
		r, err := Run(context.Background(), c.Root, l, false)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	if s := ReadResult(c.Root, l, true); s.State != "new" {
		t.Fatalf("unexpected initial state %v", s.State)
	}
	answer, err := EnsureAnswer(context.Background(), c.Root, l)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, answer, "package exercise\nfunc Next(i int)int{go func(){panic(\"TODO: Next\")}();select{}}")
	crashed := run()
	if crashed.State != "red" || len(crashed.Cases) != 1 || crashed.Cases[0] != (Case{Name: "TestNext", State: "interrupted"}) || !strings.Contains(crashed.Output, "TODO: Next") {
		t.Fatalf("lost the active test on a worker panic: %#v", crashed)
	}
	writeFile(t, answer, "package exercise\nfunc Next(i int)int{return i}")
	red := run()
	if red.State != "red" || !strings.Contains(red.Output, "got 1, want 2") || len(red.Cases) != 1 || red.Cases[0] != (Case{Name: "TestNext", State: "fail"}) {
		t.Fatalf("red feedback %#v", red)
	}
	// Save an earlier race result without requiring a C compiler in this unit test.
	oldRace := red
	oldRace.Race = true
	if _, err := history.Append(context.Background(), c.Root, l.ID, "test", []byte("package exercise\nfunc Next(i int)int{return i}"), &oldRace); err != nil {
		t.Fatal(err)
	}
	writeFile(t, answer, "package exercise\nfunc Next(i int)int{return i+1}\n")
	if got := ReadResult(c.Root, l, false); got.State != "changed" {
		t.Error("edits must invalidate the old result")
	}
	green := run()
	if green.State != "green" || len(green.Cases) != 1 || green.Cases[0] != (Case{Name: "TestNext", State: "pass"}) {
		t.Fatalf("green feedback %#v", green)
	}
	if got := ReadResult(c.Root, l, true); got.State != "changed" || got.Digest != red.Digest || !got.Race {
		t.Fatalf("normal run overwrote race record: %#v", got)
	}
	writeFile(t, answer, "package exercise\nfunc Next(i int) int { return missing }\n")
	compile := run()
	if compile.State != "red" || !strings.Contains(compile.Output, "undefined: missing") {
		t.Fatalf("compile diagnostics: %s", compile.Output)
	}
	if err := os.Remove(filepath.Join(l.Dir, "exercise_test.go")); err != nil {
		t.Fatal(err)
	}
	blocked, err := Run(context.Background(), c.Root, l, false)
	if err == nil || blocked.State != "blocked" || !strings.Contains(blocked.Output, "exercise_test.go") {
		t.Fatalf("missing baseline: %#v, %v", blocked, err)
	}
}

func TestCancelAnExecutingTest(t *testing.T) {
	c, l := fixture(t)
	marker := filepath.Join(c.Root, "started")
	writeFile(t, filepath.Join(l.Dir, "exercise_test.go"), fmt.Sprintf("package exercise\nimport (\"testing\";\"os\";\"time\")\nfunc TestLong(t *testing.T){if err:=os.WriteFile(%q,nil,0600);err!=nil{t.Fatal(err)};time.Sleep(time.Minute)}", marker))
	l = trustFixtureTests(t, l)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	done := make(chan error, 1)
	go func() { _, err := Run(ctx, c.Root, l, false); done <- err }()
	for {
		if _, err := os.Stat(marker); err == nil {
			break
		}
		select {
		case err := <-done:
			t.Fatalf("test exited before starting: %v", err)
		case <-time.After(20 * time.Millisecond):
		}
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got %v", err)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("the test did not stop after cancellation")
	}
	if got := ReadResult(c.Root, l, false); got.State != "new" {
		t.Fatalf("cancellation overwrote progress")
	}
}

func TestRaceUnavailablePreservesProgress(t *testing.T) {
	c, l := fixture(t)
	// The js/wasm target has no race detector, including when tested from macOS.
	t.Setenv("GOOS", "js")
	t.Setenv("GOARCH", "wasm")
	if _, err := Run(context.Background(), c.Root, l, true); err == nil || !strings.Contains(err.Error(), "race detection is unavailable") {
		t.Fatalf("unexpected race setup result: %v", err)
	}
	if got := ReadResult(c.Root, l, true); got.State != "new" {
		t.Fatal("race toolchain failure marked the lesson as attempted")
	}
}

func TestLongOutputRetainsFinalDiagnostics(t *testing.T) {
	var log boundedLog
	parts := []string{"first\n", strings.Repeat("中", 5000), strings.Repeat("x", 35000), strings.Repeat("y", 70), "last assertion\n"}
	for _, p := range parts {
		n, err := log.Write([]byte(p))
		if n != len(p) || err != nil {
			t.Fatal(n, err)
		}
	}
	out := log.String()
	if !log.truncated || len(out) > 25000 || !strings.HasPrefix(out, "first\n") || !strings.HasSuffix(out, "last assertion\n") {
		t.Fatalf("bounded output length %d", len(out))
	}

}

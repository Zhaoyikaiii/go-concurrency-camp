package camp

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"concurrency.camp/internal/history"
)

func TestDeleteRevisionPreservesWorkingAnswerAndRecoveryHead(t *testing.T) {
	ctx := context.Background()
	c, l := fixture(t)
	path, err := EnsureAnswer(ctx, c.Root, l)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := Revisions(ctx, c.Root, l.ID)
	if err != nil || len(rows) != 1 {
		t.Fatalf("initial history: %v, %v", rows, err)
	}
	writeFile(t, path, "saved")
	saved, err := SaveAnswer(ctx, c.Root, l)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, path, "new disk edits")
	if err := DeleteRevision(ctx, c.Root, l, rows[0].ID); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != "new disk edits" {
		t.Fatalf("deletion changed the working file: %q, %v", b, err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := DeleteRevision(ctx, c.Root, l, saved.ID); err != nil {
		t.Fatal(err)
	}
	if rows, err := Revisions(ctx, c.Root, l.ID); err != nil || len(rows) != 0 {
		t.Fatalf("history should be empty: %v, %v", rows, err)
	}
	again, err := SaveAnswer(ctx, c.Root, l)
	if err != nil || string(again.Source) != "saved" || again.ID <= saved.ID {
		t.Fatalf("lost working answer after deleting its recovery point: %+v, %v", again, err)
	}
}

func TestDeleteGradeFallsBackToPreviousAttempt(t *testing.T) {
	ctx := context.Background()
	c, l := fixture(t)
	source, err := os.ReadFile(filepath.Join(l.Dir, l.AnswerFile()))
	if err != nil {
		t.Fatal(err)
	}
	digest, err := l.backend().Prepare(c.Root, l, source)
	if err != nil {
		t.Fatal(err)
	}
	prev := Result{State: "red", Digest: digest.Digest(), At: time.Now().Add(-time.Hour)}
	if _, err := history.Append(ctx, c.Root, l.ID, "test", source, &prev); err != nil {
		t.Fatal(err)
	}
	last := Result{State: "green", Digest: digest.Digest(), At: time.Now()}
	remove, err := history.Append(ctx, c.Root, l.ID, "test", source, &last)
	if err != nil {
		t.Fatal(err)
	}
	if err := DeleteRevision(ctx, c.Root, l, remove.ID); err != nil {
		t.Fatal(err)
	}
	if got := ReadResult(c.Root, l, false); got.State != "red" || !got.At.Equal(prev.At) {
		t.Fatalf("wrong remaining grade: %+v", got)
	}
}

func TestDeleteLegacyGradeDoesNotReappear(t *testing.T) {
	ctx := context.Background()
	c, l := fixture(t)
	digest, err := fingerprint(l)
	if err != nil {
		t.Fatal(err)
	}
	for _, race := range []bool{false, true} {
		r := Result{State: "red", Digest: digest, At: time.Now(), Race: race}
		if err := save(c.Root, l, r); err != nil {
			t.Fatal(err)
		}
	}
	original, err := os.ReadFile(statePath(c.Root, l, false))
	if err != nil {
		t.Fatal(err)
	}
	rows, err := Revisions(ctx, c.Root, l.ID)
	if err != nil || len(rows) != 2 {
		t.Fatalf("legacy history: %v %v", rows, err)
	}
	for _, r := range rows {
		if !r.Result.Race {
			if err := DeleteRevision(ctx, c.Root, l, r.ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	for range 2 {
		rows, err := Revisions(ctx, c.Root, l.ID)
		if err != nil || len(rows) != 1 || !rows[0].Result.Race {
			t.Fatalf("legacy grade reimported or wrong grade removed: %v, %v", rows, err)
		}
		if got := ReadResult(c.Root, l, false); got.State != "new" {
			t.Fatalf("single-lesson fallback returned deleted result: %+v", got)
		}
		results, err := ReadResultsForCatalog(ctx, c)
		if err != nil || results[l.ID][0].State != "new" || results[l.ID][1].State != "red" {
			t.Fatalf("catalog fallback: %v, %v", results, err)
		}
	}
	after, err := os.ReadFile(statePath(c.Root, l, false))
	if err != nil || !bytes.Equal(after, original) {
		t.Fatal("changed the user's legacy JSON", err)
	}
}

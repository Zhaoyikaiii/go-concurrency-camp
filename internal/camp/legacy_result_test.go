package camp

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func fingerprint(l Lesson) (string, error) {
	data, err := os.ReadFile(filepath.Join(l.Dir, "exercise.go"))
	if err != nil {
		return "", err
	}
	return legacyDigest(l, data)
}

func TestPreTranslationGradeRemainsCurrent(t *testing.T) {
	root, err := FindRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	l := Lesson{ID: "L1-01", Dir: filepath.Join(root, "practice", "l1-01")}
	// Recorded by go/v1 before this exercise had two pinned README files.
	const previous = "go/v1:3bd0d77aba6a6685956ed58d41344ab8e0bcb8a12e674da042837a21d2e634ab"
	for _, source := range []string{"original submission", "new submission"} {
		a, err := l.backend().Prepare(t.TempDir(), l, []byte(source))
		if err != nil {
			t.Fatal(err)
		}
		if matchesRecordedDigest(l, []byte(source), a, previous) != (source == "original submission") {
			t.Fatalf("incorrect pre-translation result for %q", source)
		}
	}
}

func TestImportLegacyResultsOnlyRestoresMatchingSource(t *testing.T) {
	c, l := fixture(t)
	digest, err := fingerprint(l)
	if err != nil {
		t.Fatal(err)
	}
	ordinary := Result{State: "red", Digest: digest, At: time.Now().Add(-time.Hour), Output: "old run"}
	race := ordinary
	race.Race, race.Digest = true, "no longer matches"
	for _, result := range []Result{ordinary, race} {
		if err := save(c.Root, l, result); err != nil {
			t.Fatal(err)
		}
	}
	ctx := context.Background()
	for range 2 {
		rows, err := Revisions(ctx, c.Root, l.ID)
		if err != nil || len(rows) != 2 {
			t.Fatalf("legacy import: %v, %v", rows, err)
		}
		for _, row := range rows {
			snapshot, err := GetRevision(ctx, c.Root, l.ID, row.ID)
			if err != nil || snapshot.Result == nil || snapshot.Kind != "legacy" {
				t.Fatalf("lost legacy record: %v %v", snapshot, err)
			}
			if snapshot.Result.Race != (snapshot.Source == nil) || snapshot.Result.Output != "old run" {
				t.Fatalf("wrong match for legacy source (%v): %q", snapshot.Result.Race, snapshot.Source)
			}
		}
	}
}

func save(root string, l Lesson, r Result) error {
	p := statePath(root, l, r.Race)
	if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
		return err
	}
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return os.WriteFile(p, data, 0600)
}

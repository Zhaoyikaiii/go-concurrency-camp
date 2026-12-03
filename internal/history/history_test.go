package history

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestEmptyRevisionHistory(t *testing.T) {
	ctx := context.Background()
	root := filepath.Join(t.TempDir(), "作业 #1%")
	if rows, err := List(ctx, root, "L1-01"); err != nil || len(rows) != 0 {
		t.Fatalf("empty history: %v, %v", rows, err)
	}
	if _, err := os.Stat(filepath.Join(root, ".camp")); !os.IsNotExist(err) {
		t.Fatalf("reading an empty checkout created state: %v", err)
	}
	empty, err := Append(ctx, root, "L1-01", "save", []byte{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	latest, ok, err := LatestSource(ctx, root, "L1-01")
	if err != nil || !ok || latest.ID != empty.ID || latest.Source == nil || len(latest.Source) != 0 {
		t.Fatalf("empty source not recoverable: %+v %v %v", latest, ok, err)
	}
}

func TestDatabaseOpensOnlyCheckoutFiles(t *testing.T) {
	for _, name := range []string{".camp", "answers.db", "answers.db-journal", "answers.db-wal", "answers.db-shm", "answers.db.migrate.lock"} {
		t.Run(name, func(t *testing.T) {
			root, other := t.TempDir(), t.TempDir()
			state := filepath.Join(root, ".camp")
			link, target := state, other
			if name != ".camp" {
				if err := os.Mkdir(state, 0700); err != nil {
					t.Fatal(err)
				}
				if name != "answers.db" {
					if err := os.WriteFile(filepath.Join(state, "answers.db"), nil, 0600); err != nil {
						t.Fatal(err)
					}
				}
				link, target = filepath.Join(state, name), filepath.Join(other, "fixture")
				if err := os.WriteFile(target, nil, 0600); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Symlink(target, link); err != nil {
				t.Skipf("symlink unavailable: %v", err)
			}
			for _, mode := range []OpenMode{ReadOnly, ReadWrite, ReadWriteCreate} {
				if store, err := OpenMentor(t.Context(), root, mode); err == nil {
					if store != nil {
						store.Close()
					}
					t.Fatalf("accepted linked %s in mode %s", name, mode)
				}
			}
		})
	}
}

func TestRevisionHistory(t *testing.T) {
	ctx, root := context.Background(), t.TempDir()
	source := []byte("package exercise\n")
	saved, err := Append(ctx, root, "L1-01", "save", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	result := Result{State: "red", Digest: "digest", At: time.Now().UTC(), Output: "failure", Cases: []Case{{Name: "TestNext", State: "fail"}}}
	tested, err := Append(ctx, root, "L1-01", "test", source, &result)
	if err != nil {
		t.Fatal(err)
	}
	race := result
	race.Race, race.State = true, "green"
	if _, err := Append(ctx, root, "L1-01", "test", source, &race); err != nil {
		t.Fatal(err)
	}
	rows, err := List(ctx, root, "L1-01")
	if err != nil || len(rows) != 3 || rows[1].ID != tested.ID || rows[2].ID != saved.ID {
		t.Fatalf("revision ordering: %+v %v", rows, err)
	}
	if rows[1].Source != nil || rows[1].Result == nil || rows[1].Result.Output != "" || rows[1].Result.State != "red" {
		t.Fatal("history list should contain result metadata only")
	}
	if _, err := Get(ctx, root, "L2-01", tested.ID); err == nil {
		t.Fatal("found revision for another lesson")
	}
	full, err := Get(ctx, root, "L1-01", tested.ID)
	if err != nil || full.Result == nil || full.Result.Output != result.Output || !bytes.Equal(full.Source, source) {
		t.Fatalf("stored attempt: %+v %v", full, err)
	}
	if _, err := Append(ctx, root, "L2-01", "legacy", nil, &result); err != nil {
		t.Fatal(err)
	}
	summary, err := LatestResults(ctx, root)
	if err != nil || summary["L1-01"][0].State != "red" || summary["L1-01"][1].State != "green" || summary["L2-01"][1].State != "" {
		t.Fatalf("lesson/mode summary: %+v %v", summary, err)
	}
}

func TestConcurrentRevisionWriters(t *testing.T) {
	root := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var writers sync.WaitGroup
	for i := 0; i < 6; i++ {
		writers.Go(func() {
			if _, err := Append(ctx, root, "L1-01", "save", []byte("package exercise"), nil); err != nil {
				t.Errorf("concurrent save: %v", err)
			}
		})
	}
	writers.Wait()
	rows, err := List(ctx, root, "L1-01")
	if err != nil || len(rows) != 6 {
		t.Fatalf("concurrent history: %d rows, %v", len(rows), err)
	}
}

func TestLateGradeAndLegacyImport(t *testing.T) {
	ctx, root := context.Background(), t.TempDir()
	current := []byte("new")
	result := Result{State: "red", At: time.Now().UTC()}
	if err := RecordGrade(ctx, root, "L1-01", []byte("old"), current, result); err != nil {
		t.Fatal(err)
	}
	old := Result{State: "green", At: result.At.Add(-time.Hour)}
	for i := 0; i < 2; i++ {
		if err := ImportLegacy(ctx, root, "L1-01", []byte("old"), old); err != nil {
			t.Fatal(err)
		}
	}
	rows, err := List(ctx, root, "L1-01")
	if err != nil || len(rows) != 3 || rows[2].Kind != "legacy" {
		t.Fatalf("legacy row should appear once: %+v, %v", rows, err)
	}
	head, ok, err := LatestSource(ctx, root, "L1-01")
	if err != nil || !ok || !bytes.Equal(head.Source, current) {
		t.Fatalf("incorrect recovery head: %+v, %v", head, err)
	}
	summary, err := LatestResults(ctx, root)
	if err != nil || summary["L1-01"][0].State != "red" {
		t.Fatalf("latest graded state: %+v %v", summary, err)
	}
}

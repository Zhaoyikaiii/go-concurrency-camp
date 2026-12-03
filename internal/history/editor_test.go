package history

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestEditorPreferenceOnFreshAndExistingCheckouts(t *testing.T) {
	ctx, root := t.Context(), t.TempDir()
	read := func(want string) {
		t.Helper()
		if got, err := EditorPreference(ctx, root); err != nil || got != want {
			t.Fatalf("preference = %q, %v, want %q", got, err, want)
		}
	}
	read("")
	if err := SaveEditorPreference(ctx, root, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, ".camp")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("read or reset created state: %v", err)
	}
	r, err := Append(ctx, root, "L1-01", "save", []byte("existing answer"), nil)
	if err != nil {
		t.Fatal(err)
	}
	read("")
	var writers sync.WaitGroup
	for _, id := range []string{"one", "two", "three"} {
		writers.Go(func() {
			if err := SaveEditorPreference(ctx, root, id); err != nil {
				t.Error(err)
			}
		})
	}
	writers.Wait()
	if err := SaveEditorPreference(ctx, root, "final"); err != nil {
		t.Fatal(err)
	}
	read("final")
	db, err := sql.Open("sqlite", filepath.Join(root, ".camp", "answers.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var count int
	if err := db.QueryRow("SELECT count(*) FROM checkout_preferences WHERE updated_at IS NOT NULL").Scan(&count); err != nil || count != 1 {
		t.Fatalf("saved rows = %d, %v", count, err)
	}
	if err := SaveEditorPreference(ctx, root, ""); err != nil {
		t.Fatal(err)
	}
	read("")
	if got, err := Get(ctx, root, "L1-01", r.ID); err != nil || string(got.Source) != "existing answer" {
		t.Fatalf("answer after changing editor: %+v, %v", got, err)
	}
}

package camp

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"concurrency.camp/internal/history"
)

func TestRestoreInitialAnswerUsesImportedTextAndBacksUpDraft(t *testing.T) {
	ctx, root := t.Context(), t.TempDir()
	l := Lesson{ID: "TEXT-01", Dir: root, provider: textFixture{}}
	template := filepath.Join(l.Dir, l.AnswerFile())
	writeFile(t, template, "original text")
	// Stored grades can predate the import of the first working answer.
	if _, err := history.Append(ctx, root, l.ID, "legacy", []byte("older submission"), nil); err != nil {
		t.Fatal(err)
	}
	first, err := RestoreInitialAnswer(ctx, root, l)
	if err != nil || first.Changed || first.Revision.Kind != "initial" || first.Revision.ID == 0 {
		t.Fatalf("first use: %+v %v", first, err)
	}
	path := AnswerPath(root, l)
	writeFile(t, template, "updated template")
	writeFile(t, path, "work in progress")
	result, err := RestoreInitialAnswer(ctx, root, l)
	if err != nil || !result.Changed || result.Revision.Kind != "restore" {
		t.Fatalf("restore: %+v %v", result, err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "original text" {
		t.Fatalf("wrong answer: %q %v", data, err)
	}
	rows, err := Revisions(ctx, root, l.ID)
	if err != nil || len(rows) != 4 || rows[1].Kind != "before-restore" {
		t.Fatalf("missing backup: %+v %v", rows, err)
	}
	backup, err := GetRevision(ctx, root, l.ID, rows[1].ID)
	if err != nil || string(backup.Source) != "work in progress" {
		t.Fatalf("wrong backup: %+v %v", backup, err)
	}
}

func TestRestoreInitialAnswerAfterDeletingHistory(t *testing.T) {
	ctx := t.Context()
	c, l := fixture(t)
	saved, err := SaveAnswer(ctx, c.Root, l)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := Revisions(ctx, c.Root, l.ID)
	if err != nil || len(rows) != 2 {
		t.Fatalf("fixture history: %v %v", rows, err)
	}
	for _, r := range rows {
		if err := DeleteRevision(ctx, c.Root, l, r.ID); err != nil {
			t.Fatal(err)
		}
	}
	path := AnswerPath(c.Root, l)
	writeFile(t, path, "unsaved draft")
	restored, err := RestoreInitialAnswer(ctx, c.Root, l)
	if err != nil || !restored.Changed || !bytes.Equal(restored.Revision.Source, saved.Source) {
		t.Fatalf("reset without initial row: %+v %v", restored, err)
	}
	if data, err := os.ReadFile(path); err != nil || !bytes.Equal(data, saved.Source) {
		t.Fatalf("wrong restored file: %q %v", data, err)
	}
	// A second reset uses the template again. Its result must still refer to
	// a real recovery checkpoint without adding a redundant history entry.
	again, err := RestoreInitialAnswer(ctx, c.Root, l)
	if err != nil || again.Changed || again.Revision.ID != restored.Revision.ID || again.Revision.ID == 0 {
		t.Fatalf("second reset: %+v %v", again, err)
	}
	rows, err = Revisions(ctx, c.Root, l.ID)
	if err != nil || len(rows) != 2 || rows[1].Kind != "before-restore" {
		t.Fatalf("wrong history after reset: %v %v", rows, err)
	}
}

func TestRestoreInitialAnswerMissingTemplatePreservesDraft(t *testing.T) {
	ctx := t.Context()
	c, l := fixture(t)
	path, err := EnsureAnswer(ctx, c.Root, l)
	if err != nil {
		t.Fatal(err)
	}
	initial, found, err := history.InitialSource(ctx, c.Root, l.ID)
	if err != nil || !found {
		t.Fatalf("missing initial import: %v", err)
	}
	if err := DeleteRevision(ctx, c.Root, l, initial.ID); err != nil {
		t.Fatal(err)
	}
	writeFile(t, path, "older saved revision")
	if _, err := SaveAnswer(ctx, c.Root, l); err != nil {
		t.Fatal(err)
	}
	writeFile(t, path, "current disk draft")
	if err := os.Remove(filepath.Join(l.Dir, l.AnswerFile())); err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreInitialAnswer(ctx, c.Root, l); !os.IsNotExist(err) {
		t.Fatalf("expected a missing template error, got %v", err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "current disk draft" {
		t.Fatalf("draft changed after failed reset: %q %v", data, err)
	}
	rows, err := Revisions(ctx, c.Root, l.ID)
	if err != nil || len(rows) != 1 || rows[0].Kind != "save" {
		t.Fatalf("failed reset changed history: %v %v", rows, err)
	}
}

package camp

import (
	"bytes"
	"os"
	"testing"
)

func TestAlreadyMatchingRestoreKeepsAnswerRecoverable(t *testing.T) {
	c, l := fixture(t)
	ctx := t.Context()
	path, err := EnsureAnswer(ctx, c.Root, l)
	if err != nil {
		t.Fatal(err)
	}
	old, err := SaveAnswer(ctx, c.Root, l)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, path, "different revision")
	if _, err := SaveAnswer(ctx, c.Root, l); err != nil {
		t.Fatal(err)
	}
	// The editor has already put the old bytes back on disk.
	writeFile(t, path, string(old.Source))
	result, err := RestoreAnswer(ctx, c.Root, l, old.ID)
	if err != nil || result.Changed || result.Revision.ID == old.ID {
		t.Fatalf("missing recovery checkpoint: %+v, %v", result, err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if _, err := EnsureAnswer(ctx, c.Root, l); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(data, old.Source) {
		t.Fatalf("rebuilt answer does not match the restored version: %v", err)
	}
	before, err := Revisions(ctx, c.Root, l.ID)
	if err != nil {
		t.Fatal(err)
	}
	result, err = RestoreAnswer(ctx, c.Root, l, old.ID)
	if err != nil || result.Changed {
		t.Fatalf("unexpected second restore: %+v, %v", result, err)
	}
	after, err := Revisions(ctx, c.Root, l.ID)
	if err != nil || len(after) != len(before) {
		t.Fatalf("repeated restore created another revision: %d -> %d, %v", len(before), len(after), err)
	}
}

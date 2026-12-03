package history

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestDeleteMigratesV1InPlace(t *testing.T) {
	ctx, root := context.Background(), t.TempDir()
	path := filepath.Join(root, ".camp", "answers.db")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	// This is the schema emitted by Ent for user_version 1.
	const v1 = `CREATE TABLE revisions (id integer NOT NULL PRIMARY KEY AUTOINCREMENT,
		lesson_id text NOT NULL, kind text NOT NULL, created_at datetime NOT NULL, source text NULL,
		state text NULL, race bool NOT NULL DEFAULT (false), digest text NULL, result blob NULL);
		CREATE INDEX revision_lesson_id_id ON revisions (lesson_id, id);
		CREATE INDEX revision_lesson_id_race_id ON revisions (lesson_id, race, id);
		PRAGMA user_version = 1;`
	if _, err := db.Exec(v1); err != nil {
		t.Fatal(err)
	}
	at := time.Now().UTC()
	if _, err := db.Exec("INSERT INTO revisions (id,lesson_id,kind,source,created_at) VALUES (31,'L1-01','legacy','old',?),(44,'L1-02','save','other',?)", at, at); err != nil {
		t.Fatal(err)
	}
	if err := Delete(ctx, root, "L1-02", 31); err == nil {
		t.Fatal("deleted another lesson's row")
	}
	if err := Delete(ctx, root, "L1-01", 31); err != nil {
		t.Fatal(err)
	}
	if err := Delete(ctx, root, "L1-01", 31); err == nil {
		t.Fatal("deleted an already removed revision")
	}
	other, err := Get(ctx, root, "L1-02", 44)
	if err != nil || string(other.Source) != "other" {
		t.Fatalf("other v1 answer lost: %+v, %v", other, err)
	}
	var version, remaining int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != schemaVersion {
		t.Fatalf("schema version %d, %v", version, err)
	}
	if err := db.QueryRow("SELECT count(*) FROM revisions WHERE id=31").Scan(&remaining); err != nil || remaining != 0 {
		t.Fatalf("old source still on deleted row: %d, %v", remaining, err)
	}
	if hidden, err := LegacyDeleted(ctx, root, "L1-01", false); err != nil || !hidden {
		t.Fatalf("legacy JSON not suppressed: %v, %v", hidden, err)
	}
}

func TestConcurrentDeleteAndLegacyImport(t *testing.T) {
	ctx, root := context.Background(), t.TempDir()
	result := Result{State: "green", At: time.Now()}
	old, err := Append(ctx, root, "L1-01", "legacy", []byte("old"), &result)
	if err != nil {
		t.Fatal(err)
	}
	var workers sync.WaitGroup
	for range 4 {
		workers.Go(func() {
			if err := ImportLegacy(ctx, root, "L1-01", []byte("old"), result); err != nil {
				t.Error(err)
			}
		})
	}
	if err := Delete(ctx, root, "L1-01", old.ID); err != nil {
		t.Error(err)
	}
	workers.Wait()
	if rows, err := List(ctx, root, "L1-01"); err != nil || len(rows) != 0 {
		t.Fatalf("deleted import reappeared: %v, %v", rows, err)
	}
}

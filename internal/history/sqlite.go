package history

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"concurrency.camp/internal/ent"
	"concurrency.camp/internal/i18n"
	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/gofrs/flock"
	_ "modernc.org/sqlite"
)

// Read-only callers can query a fresh checkout without creating an empty database.
func openRevisions(ctx context.Context, root string, create bool) (*ent.Client, error) {
	path, err := filepath.Abs(filepath.Join(root, ".camp", "answers.db"))
	if err != nil {
		return nil, err
	}
	if create {
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return nil, err
		}
	} else if _, err := os.Stat(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	// SQLite waits for another writer before starting a write transaction.
	dsn := "file:" + (&url.URL{Path: filepath.ToSlash(path)}).EscapedPath() +
		"?_pragma=foreign_keys(1)&_pragma=busy_timeout(10000)&_txlock=immediate"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.SQLite, db)))
	if err := migrateRevisions(ctx, path, db, client); err != nil {
		client.Close()
		return nil, fmt.Errorf(i18n.Text("history.database.open"), path, err)
	}
	return client, nil
}

func migrateRevisions(ctx context.Context, path string, db *sql.DB, client *ent.Client) error {
	const schemaVersion = 2
	var version int
	readVersion := func() error { return db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version) }
	if err := readVersion(); err != nil {
		return err
	}
	if version < schemaVersion {
		// Serialize migrations when two CLI or TUI processes start together.
		lock := flock.New(path + ".migrate.lock")
		defer lock.Close()
		if _, err := lock.TryLockContext(ctx, 25*time.Millisecond); err != nil {
			return err
		}
		if err := readVersion(); err != nil {
			return err
		}
		if version < schemaVersion {
			if err := client.Schema.Create(ctx); err != nil {
				return err
			}
			_, err := db.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", schemaVersion))
			return err
		}
	}
	if version != schemaVersion {
		return fmt.Errorf(i18n.Text("history.database.version"), version)
	}
	return nil
}

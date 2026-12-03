package history

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"concurrency.camp/internal/checkout"
	"concurrency.camp/internal/ent"
	"concurrency.camp/internal/ent/migrate"
	"concurrency.camp/internal/i18n"
	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/gofrs/flock"
	"modernc.org/sqlite"
)

// OpenMode selects how SQLite opens the answer database.
type OpenMode string

const (
	ReadOnly        OpenMode = "ro"
	ReadWrite       OpenMode = "rw"
	ReadWriteCreate OpenMode = "rwc"
)

// Reading a fresh checkout does not create an empty database.
func openRevisions(ctx context.Context, root string, mode OpenMode) (*ent.Client, error) {
	db, err := openDatabase(ctx, root, mode)
	if err != nil || db == nil {
		return nil, err
	}
	return ent.NewClient(ent.Driver(entsql.OpenDB(dialect.SQLite, db))), nil
}

func openDatabase(ctx context.Context, root string, mode OpenMode) (*sql.DB, error) {
	db, path, err := connectDatabase(root, mode)
	if err != nil || db == nil {
		return nil, err
	}
	if err := prepareSchema(ctx, path, db, mode); err != nil {
		db.Close()
		return nil, fmt.Errorf(i18n.Text("history.database.open"), path, err)
	}
	return db, nil
}

func connectDatabase(root string, mode OpenMode) (*sql.DB, string, error) {
	location, err := locateDatabase(root, mode)
	if mode != ReadWriteCreate && errors.Is(err, os.ErrNotExist) {
		return nil, "", nil
	}
	if err != nil {
		return nil, "", err
	}
	db := sql.OpenDB(location)
	db.SetMaxOpenConns(1)
	return db, location.path, nil
}

// SQLite opens filenames itself, including when database/sql replaces a connection.
// Keep the checkout directory and file identity for each physical open.
type databaseLocation struct {
	path      string
	mode      OpenMode
	dir, file os.FileInfo
}

func locateDatabase(root string, mode OpenMode) (*databaseLocation, error) {
	dir, err := checkout.OpenState(root, mode == ReadWriteCreate)
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	const name = "answers.db"
	if mode == ReadWriteCreate {
		// Create through the rooted handle. SQLite only receives ro or rw.
		f, err := dir.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
		if err == nil {
			err = f.Close()
		}
		if err != nil && !errors.Is(err, os.ErrExist) {
			return nil, err
		}
		mode = ReadWrite
	}
	info, err := dir.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s must be a regular file", name)
	}
	parent, err := dir.Stat(".")
	if err != nil {
		return nil, err
	}
	base, err := filepath.Abs(root)
	if err == nil {
		base, err = filepath.EvalSymlinks(base)
	}
	if err != nil {
		return nil, err
	}
	return &databaseLocation{path: filepath.Join(base, ".camp", name), mode: mode, dir: parent, file: info}, nil
}

func (loc *databaseLocation) Driver() driver.Driver { return &sqlite.Driver{} }

func (loc *databaseLocation) checkFiles(path string) error {
	parent, err := os.Lstat(filepath.Dir(path))
	if err != nil || !os.SameFile(loc.dir, parent) {
		return errors.New("the camp database directory changed")
	}
	file, err := os.Lstat(path)
	if err != nil || !os.SameFile(loc.file, file) {
		return errors.New("the camp database file changed")
	}
	for _, suffix := range []string{"-journal", "-wal", "-shm", ".migrate.lock"} {
		info, err := os.Lstat(path + suffix)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("answers.db%s must be a regular file", suffix)
		}
	}
	return nil
}

func (loc *databaseLocation) Connect(ctx context.Context) (driver.Conn, error) {
	if err := loc.checkFiles(loc.path); err != nil {
		return nil, err
	}
	dsn := "file:" + (&url.URL{Path: filepath.ToSlash(loc.path)}).EscapedPath() +
		"?mode=" + string(loc.mode) + "&_pragma=foreign_keys(1)&_pragma=busy_timeout(10000)&_txlock=immediate"
	conn, err := loc.Driver().Open(dsn)
	if err != nil {
		return nil, err
	}
	// Check the filename resolved by SQLite before giving any caller the connection.
	rows, err := conn.(driver.QueryerContext).QueryContext(ctx, "PRAGMA database_list", nil)
	if err == nil {
		var row [3]driver.Value
		err = rows.Next(row[:])
		rows.Close()
		actual, ok := row[2].(string)
		if err == nil {
			if !ok || row[1] != "main" || !filepath.IsAbs(actual) || filepath.Base(actual) != "answers.db" {
				err = errors.New("unexpected SQLite database location")
			} else {
				err = loc.checkFiles(actual)
			}
		}
	}
	if err != nil {
		conn.Close()
		return nil, err
	}
	return conn, nil
}

const schemaVersion = 4

func prepareSchema(ctx context.Context, path string, db *sql.DB, mode OpenMode) error {
	var version int
	readVersion := func() error { return db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version) }
	if err := readVersion(); err != nil {
		return err
	}
	if version < schemaVersion && mode != ReadOnly {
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
			if err := migrate.NewSchema(entsql.OpenDB(dialect.SQLite, db)).Create(ctx); err != nil {
				return err
			}
			_, err := db.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", schemaVersion))
			return err
		}
	}
	if version != schemaVersion {
		return fmt.Errorf(i18n.Text("history.database.version"), version, schemaVersion)
	}
	return nil
}

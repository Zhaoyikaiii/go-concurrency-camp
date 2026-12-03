package history

import (
	"context"
	"database/sql"
	"errors"
)

const editorKey = "editor"

// EditorPreference reads the checkout's explicitly chosen IDE. The optional
// table is created on the first choice, so existing answer databases read as auto.
func EditorPreference(ctx context.Context, root string) (string, error) {
	db, _, err := connectDatabase(root, ReadOnly)
	if err != nil || db == nil {
		return "", err
	}
	defer db.Close()
	var exists bool
	if err := db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM sqlite_schema WHERE type = 'table' AND name = 'checkout_preferences')").Scan(&exists); err != nil || !exists {
		return "", err
	}
	var editor string
	err = db.QueryRowContext(ctx, "SELECT value FROM checkout_preferences WHERE key = ?", editorKey).Scan(&editor)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return editor, err
}

// SaveEditorPreference atomically replaces the single preference. An empty
// choice restores automatic selection.
func SaveEditorPreference(ctx context.Context, root, editor string) error {
	mode := ReadWriteCreate
	if editor == "" {
		mode = ReadWrite
	}
	db, err := openDatabase(ctx, root, mode)
	if err != nil || db == nil {
		return err
	}
	defer db.Close()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS checkout_preferences (
		key TEXT PRIMARY KEY NOT NULL, value TEXT NOT NULL, updated_at TEXT NOT NULL
	)`); err != nil {
		return err
	}
	if editor == "" {
		_, err = tx.ExecContext(ctx, "DELETE FROM checkout_preferences WHERE key = ?", editorKey)
	} else {
		_, err = tx.ExecContext(ctx, `INSERT INTO checkout_preferences (key, value, updated_at)
			VALUES (?, ?, CURRENT_TIMESTAMP) ON CONFLICT(key) DO UPDATE
			SET value = excluded.value, updated_at = excluded.updated_at
			WHERE checkout_preferences.value <> excluded.value`, editorKey, editor)
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

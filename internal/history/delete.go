package history

import (
	"context"
	"fmt"

	"concurrency.camp/internal/ent"
	"concurrency.camp/internal/ent/legacydeletion"
	"concurrency.camp/internal/ent/revision"
	"concurrency.camp/internal/i18n"
)

// Delete removes one lesson's revision and any source and grading output it held.
func Delete(ctx context.Context, root, lessonID string, id int) error {
	client, err := openRevisions(ctx, root, ReadWrite)
	if err != nil {
		return err
	}
	missing := fmt.Errorf(i18n.Text("history.revision.unknown"), lessonID, id)
	if client == nil {
		return missing
	}
	defer client.Close()
	tx, err := client.Tx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	row, err := tx.Revision.Query().Where(revision.LessonIDEQ(lessonID), revision.IDEQ(id)).
		Select(revision.FieldID, revision.FieldKind, revision.FieldRace).Only(ctx)
	if ent.IsNotFound(err) {
		return missing
	}
	if err != nil {
		return err
	}
	if row.Kind == "legacy" {
		if err := tx.LegacyDeletion.Create().SetLessonID(lessonID).SetRace(row.Race).Exec(ctx); err != nil {
			return err
		}
	}
	if err := tx.Revision.DeleteOne(row).Exec(ctx); err != nil {
		return err
	}
	return tx.Commit()
}

// LegacyDeleted also covers the read-only fallback to an original JSON file.
func LegacyDeleted(ctx context.Context, root, lessonID string, race bool) (bool, error) {
	client, err := openRevisions(ctx, root, ReadOnly)
	if err != nil || client == nil {
		return false, err
	}
	defer client.Close()
	return legacyDeleted(ctx, client.LegacyDeletion, lessonID, race)
}

func legacyDeleted(ctx context.Context, deletions *ent.LegacyDeletionClient, lessonID string, race bool) (bool, error) {
	return deletions.Query().Where(legacydeletion.LessonIDEQ(lessonID), legacydeletion.RaceEQ(race)).Exist(ctx)
}

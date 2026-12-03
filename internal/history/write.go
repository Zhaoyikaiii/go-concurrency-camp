package history

import (
	"bytes"
	"context"
	"encoding/json"
	"time"

	"concurrency.camp/internal/ent"
	"concurrency.camp/internal/ent/revision"
)

// Append saves an immutable revision. A nil source represents a record with no answer.
func Append(ctx context.Context, root, lessonID, kind string, source []byte, result *Result) (Revision, error) {
	client, err := openRevisions(ctx, root, ReadWriteCreate)
	if err != nil {
		return Revision{}, err
	}
	defer client.Close()
	return appendRevision(ctx, client.Revision, lessonID, kind, source, result)
}

// RecordGrade keeps a verdict with the tested bytes. If the working copy changed
// during grading, the newer source becomes the recovery head in the same transaction.
func RecordGrade(ctx context.Context, root, lessonID string, source, current []byte, result Result) error {
	kind := "test"
	if result.State == "blocked" {
		kind = "blocked"
	}
	if bytes.Equal(source, current) {
		_, err := Append(ctx, root, lessonID, kind, source, &result)
		return err
	}
	client, err := openRevisions(ctx, root, ReadWriteCreate)
	if err != nil {
		return err
	}
	defer client.Close()
	tx, err := client.Tx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := appendRevision(ctx, tx.Revision, lessonID, kind, source, &result); err != nil {
		return err
	}
	if _, err := appendRevision(ctx, tx.Revision, lessonID, "save", current, nil); err != nil {
		return err
	}
	return tx.Commit()
}

// ImportLegacy records the first imported result for this lesson and test mode.
func ImportLegacy(ctx context.Context, root, lessonID string, source []byte, result Result) error {
	client, err := openRevisions(ctx, root, ReadWriteCreate)
	if err != nil {
		return err
	}
	defer client.Close()
	tx, err := client.Tx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	deleted, err := legacyDeleted(ctx, tx.LegacyDeletion, lessonID, result.Race)
	if err != nil || deleted {
		return err
	}
	exists, err := tx.Revision.Query().Where(revision.LessonIDEQ(lessonID),
		revision.KindEQ("legacy"), revision.RaceEQ(result.Race)).Exist(ctx)
	if err != nil || exists {
		return err
	}
	if _, err := appendRevision(ctx, tx.Revision, lessonID, "legacy", source, &result); err != nil {
		return err
	}
	return tx.Commit()
}

func appendRevision(ctx context.Context, revisions *ent.RevisionClient, lessonID, kind string, source []byte, result *Result) (Revision, error) {
	at := time.Now().UTC()
	builder := revisions.Create().SetLessonID(lessonID).SetKind(kind)
	if source != nil {
		builder.SetSource(string(source))
	}
	if result != nil {
		blob, err := json.Marshal(result)
		if err != nil {
			return Revision{}, err
		}
		at = result.At.UTC()
		builder.SetState(result.State).SetRace(result.Race).SetDigest(result.Digest).SetResult(blob)
	}
	row, err := builder.SetCreatedAt(at).Save(ctx)
	if err != nil {
		return Revision{}, err
	}
	return decodeRevision(row)
}

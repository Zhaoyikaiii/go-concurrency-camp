package camp

import (
	"context"
	"errors"
	"os"

	"concurrency.camp/internal/history"
)

type Revision = history.Revision
type Result = history.Result
type Case = history.Case

func Revisions(ctx context.Context, root, lessonID string) ([]Revision, error) {
	if err := importLegacyResults(ctx, root, lessonID); err != nil {
		return nil, err
	}
	return history.List(ctx, root, lessonID)
}

func GetRevision(ctx context.Context, root, lessonID string, id int) (Revision, error) {
	return history.Get(ctx, root, lessonID, id)
}

func DeleteRevision(ctx context.Context, root string, l Lesson, id int) error {
	path := AnswerPath(root, l)
	lock, err := lockAnswer(ctx, path)
	if err != nil {
		return err
	}
	defer lock.Unlock()
	if err := preserveRecoveryHead(ctx, root, l.ID, id, path); err != nil {
		return err
	}
	return history.Delete(ctx, root, l.ID, id)
}

// If the working file is missing, the newest stored source is effectively the
// current answer. Materialize it before dropping its only recovery point.
func preserveRecoveryHead(ctx context.Context, root, lessonID string, id int, path string) error {
	_, err := os.Lstat(path)
	if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	head, ok, err := history.LatestSource(ctx, root, lessonID)
	if err != nil || !ok || head.ID != id {
		return err
	}
	return writeAnswerFile(path, head.Source)
}

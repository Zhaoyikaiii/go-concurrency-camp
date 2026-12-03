package camp

import (
	"context"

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

package camp

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"

	"concurrency.camp/internal/history"
)

// Changed reports whether the restore replaced the contents of the working answer.
type RestoreResult struct {
	Revision Revision
	Changed  bool
}

func RestoreAnswer(ctx context.Context, root string, l Lesson, id int) (RestoreResult, error) {
	path := AnswerPath(root, l)
	lock, err := lockAnswer(ctx, path)
	if err != nil {
		return RestoreResult{}, err
	}
	defer lock.Unlock()
	target, err := GetRevision(ctx, root, l.ID, id)
	if err != nil {
		return RestoreResult{}, err
	}
	if target.Source == nil {
		return RestoreResult{}, fmt.Errorf("记录 #%d 没有可恢复的答案源码", id)
	}
	if err := materializeAnswer(ctx, root, l, path); err != nil {
		return RestoreResult{}, err
	}
	current, err := os.ReadFile(path)
	if err != nil {
		return RestoreResult{}, err
	}
	if bytes.Equal(current, target.Source) {
		return checkpointMatchingAnswer(ctx, root, target)
	}
	return replaceAnswer(ctx, root, path, current, target)
}

// An editor may already have put the selected version on disk. Only record it
// again if recovery from SQLite would otherwise bring back different bytes.
func checkpointMatchingAnswer(ctx context.Context, root string, target Revision) (RestoreResult, error) {
	last, ok, err := history.LatestSource(ctx, root, target.LessonID)
	if err != nil {
		return RestoreResult{}, err
	}
	if ok && bytes.Equal(last.Source, target.Source) {
		return RestoreResult{Revision: target}, nil
	}
	restored, err := history.Append(ctx, root, target.LessonID, "restore", target.Source, nil)
	return RestoreResult{Revision: restored}, err
}

// The caller holds the lesson lock for both the file and database changes.
func replaceAnswer(ctx context.Context, root, path string, current []byte, target Revision) (RestoreResult, error) {
	if _, err := history.Append(ctx, root, target.LessonID, "before-restore", current, nil); err != nil {
		return RestoreResult{}, err
	}
	if err := writeAnswerFile(path, target.Source); err != nil {
		return RestoreResult{}, err
	}
	restored, err := history.Append(ctx, root, target.LessonID, "restore", target.Source, nil)
	if err != nil {
		return RestoreResult{}, errors.Join(err, writeAnswerFile(path, current))
	}
	return RestoreResult{Revision: restored, Changed: true}, nil
}

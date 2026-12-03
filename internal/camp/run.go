package camp

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"concurrency.camp/internal/history"
	"concurrency.camp/internal/i18n"
)

func Run(ctx context.Context, root string, l Lesson, race bool) (Result, error) {
	if race && !l.SupportsRace() {
		return Result{}, fmt.Errorf(i18n.Text("test.race.unsupported"), l.ID)
	}
	answer, err := EnsureAnswer(ctx, root, l)
	if err != nil {
		return Result{}, err
	}
	source, err := readAnswerFile(root, answer)
	if err != nil {
		return Result{}, err
	}
	assessment, err := l.backend().Prepare(root, l, source)
	if err != nil {
		blocked := Result{State: "blocked", Race: race, At: time.Now(), Output: err.Error()}
		return blocked, errors.Join(err, recordAttempt(ctx, root, l, source, blocked))
	}
	r, err := assessment.Run(ctx, race)
	if err != nil {
		return Result{}, err
	}
	r.Digest = assessment.Digest()
	r.Race = race
	if r.At.IsZero() {
		r.At = time.Now()
	}
	if err := recordAttempt(ctx, root, l, source, r); err != nil {
		return r, fmt.Errorf(i18n.Text("test.result.record"), err)
	}
	return checkCurrentResult(root, l, r), nil
}

// A restore or editor save may finish while go test is running. The
// historical grade belongs to the submitted bytes, but the newest recovery
// point should hold the answer the learner is currently working on.
func recordAttempt(ctx context.Context, root string, l Lesson, source []byte, r Result) error {
	answer := AnswerPath(root, l)
	lock, err := lockAnswer(ctx, answer)
	if err != nil {
		return err
	}
	defer lock.Unlock()
	current, err := readAnswerFile(root, answer)
	if errors.Is(err, os.ErrNotExist) {
		current = source
	} else if err != nil {
		return err
	}
	return history.RecordGrade(ctx, root, l.ID, source, current, r)
}

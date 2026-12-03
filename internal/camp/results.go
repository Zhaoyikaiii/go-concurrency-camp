package camp

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"concurrency.camp/internal/history"
	"concurrency.camp/internal/i18n"
)

func ReadResult(root string, l Lesson, race bool) Result {
	ctx := context.Background()
	r, found, err := history.LatestResult(ctx, root, l.ID, race)
	if err == nil && !found {
		r, err = visibleLegacyResult(ctx, root, l, race)
	}
	if err != nil {
		return Result{State: "blocked", Output: err.Error()}
	}
	return checkCurrentResult(root, l, r)
}

func checkCurrentResult(root string, l Lesson, r Result) Result {
	if r.At.IsZero() {
		return r
	}
	source, err := currentAnswerBytes(root, l)
	if err != nil {
		r.State, r.Output = "blocked", err.Error()
		return r
	}
	assessment, err := l.backend().Prepare(root, l, source)
	if err != nil {
		r.State, r.Output = "blocked", err.Error()
		return r
	}
	if !matchesRecordedDigest(l, source, assessment, r.Digest) {
		r.State = "changed"
	}
	return r
}

// Inspecting the catalog should not materialize answers in the editor workspace.
func currentAnswerBytes(root string, l Lesson) ([]byte, error) {
	data, err := os.ReadFile(AnswerPath(root, l))
	if !errors.Is(err, os.ErrNotExist) {
		return data, err
	}
	last, ok, err := history.LatestSource(context.Background(), root, l.ID)
	if err != nil || ok {
		return last.Source, err
	}
	return os.ReadFile(filepath.Join(l.Dir, l.AnswerFile()))
}

func ReadResultsForCatalog(ctx context.Context, c Catalog) (map[string][2]Result, error) {
	results, err := history.LatestResults(ctx, c.Root)
	if err != nil {
		return nil, err
	}
	if results == nil {
		results = make(map[string][2]Result)
	}
	for _, l := range c.Lessons {
		pair := results[l.ID]
		for i := range pair {
			if pair[i].At.IsZero() {
				pair[i], err = visibleLegacyResult(ctx, c.Root, l, i == 1)
				if err != nil {
					return nil, err
				}
			}
			pair[i] = checkCurrentResult(c.Root, l, pair[i])
		}
		results[l.ID] = pair
	}
	return results, nil
}

func Label(r Result) string {
	switch r.State {
	case "green":
		if r.Race {
			return i18n.Text("result.passedRace")
		}
		return i18n.Text("result.passed")
	case "red":
		return i18n.Text("result.failed")
	case "changed":
		return i18n.Text("result.changed")
	case "blocked":
		return i18n.Text("result.blocked")
	}
	return i18n.Text("result.untried")
}

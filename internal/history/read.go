package history

import (
	"context"
	"encoding/json"
	"fmt"

	"concurrency.camp/internal/ent"
	"concurrency.camp/internal/ent/predicate"
	"concurrency.camp/internal/ent/revision"
	"concurrency.camp/internal/i18n"
	entsql "entgo.io/ent/dialect/sql"
)

func decodeRevision(row *ent.Revision) (Revision, error) {
	r := Revision{ID: row.ID, LessonID: row.LessonID, Kind: row.Kind, At: row.CreatedAt}
	if row.Source != nil {
		r.Source = []byte(*row.Source)
	}
	if row.State != "" {
		r.Result = &Result{At: row.CreatedAt, State: row.State, Digest: row.Digest, Race: row.Race}
	}
	if row.Result != nil {
		if err := json.Unmarshal(row.Result, &r.Result); err != nil {
			return Revision{}, fmt.Errorf(i18n.Text("history.result.invalid"), row.ID, err)
		}
	}
	return r, nil
}

func metadataFields() []string {
	return []string{revision.FieldID, revision.FieldLessonID, revision.FieldKind,
		revision.FieldCreatedAt, revision.FieldState, revision.FieldDigest, revision.FieldRace}
}

// List returns revision metadata in reverse chronological order.
func List(ctx context.Context, root, lessonID string) ([]Revision, error) {
	client, err := openRevisions(ctx, root, ReadOnly)
	if err != nil || client == nil {
		return nil, err
	}
	defer client.Close()
	rows, err := client.Revision.Query().Where(revision.LessonIDEQ(lessonID)).
		Order(ent.Desc(revision.FieldCreatedAt), ent.Desc(revision.FieldID)).Select(metadataFields()...).All(ctx)
	if err != nil {
		return nil, err
	}
	records := make([]Revision, 0, len(rows))
	for _, row := range rows {
		r, err := decodeRevision(row)
		if err != nil {
			return nil, err
		}
		records = append(records, r)
	}
	return records, nil
}

// Get returns one lesson revision, including its source and grading output.
func Get(ctx context.Context, root, lessonID string, id int) (Revision, error) {
	client, err := openRevisions(ctx, root, ReadOnly)
	if err != nil {
		return Revision{}, err
	}
	if client != nil {
		defer client.Close()
		row, err := client.Revision.Query().Where(revision.LessonIDEQ(lessonID), revision.IDEQ(id)).Only(ctx)
		if err == nil {
			return decodeRevision(row)
		}
		if !ent.IsNotFound(err) {
			return Revision{}, err
		}
	}
	return Revision{}, fmt.Errorf(i18n.Text("history.revision.unknown"), lessonID, id)
}

// LatestSource returns the newest recoverable working copy.
func LatestSource(ctx context.Context, root, lessonID string) (Revision, bool, error) {
	return sourceRevision(ctx, root, lessonID, revision.KindNEQ("legacy"), ent.Desc(revision.FieldID))
}

// InitialSource returns the answer imported when the lesson was first opened.
func InitialSource(ctx context.Context, root, lessonID string) (Revision, bool, error) {
	return sourceRevision(ctx, root, lessonID, revision.KindEQ("initial"), ent.Asc(revision.FieldID))
}

func sourceRevision(ctx context.Context, root, lessonID string, kind predicate.Revision, order revision.OrderOption) (Revision, bool, error) {
	client, err := openRevisions(ctx, root, ReadOnly)
	if err != nil || client == nil {
		return Revision{}, false, err
	}
	defer client.Close()
	row, err := client.Revision.Query().Where(revision.LessonIDEQ(lessonID), revision.SourceNotNil(), kind).
		Order(order).First(ctx)
	if ent.IsNotFound(err) {
		return Revision{}, false, nil
	}
	if err != nil {
		return Revision{}, false, err
	}
	r, err := decodeRevision(row)
	return r, err == nil, err
}

// LatestResult returns the full result of the most recent attempt in this mode.
func LatestResult(ctx context.Context, root, lessonID string, race bool) (Result, bool, error) {
	client, err := openRevisions(ctx, root, ReadOnly)
	if err != nil || client == nil {
		return Result{}, false, err
	}
	defer client.Close()
	row, err := client.Revision.Query().Where(revision.LessonIDEQ(lessonID), revision.RaceEQ(race), revision.ResultNotNil()).
		Order(ent.Desc(revision.FieldCreatedAt), ent.Desc(revision.FieldID)).Select(revision.FieldResult).First(ctx)
	if ent.IsNotFound(err) {
		return Result{}, false, nil
	}
	if err != nil {
		return Result{}, false, err
	}
	var r Result
	err = json.Unmarshal(row.Result, &r)
	return r, err == nil, err
}

// LatestResults returns the newest verdict metadata for each lesson and mode.
func LatestResults(ctx context.Context, root string) (map[string][2]Result, error) {
	client, err := openRevisions(ctx, root, ReadOnly)
	if err != nil || client == nil {
		return nil, err
	}
	defer client.Close()
	rows, err := client.Revision.Query().Where(func(s *entsql.Selector) {
		t := entsql.Table(revision.Table).As("graded")
		latest := entsql.Select(t.C(revision.FieldID)).From(t).
			Where(entsql.ColumnsEQ(t.C(revision.FieldLessonID), s.C(revision.FieldLessonID))).
			Where(entsql.ColumnsEQ(t.C(revision.FieldRace), s.C(revision.FieldRace))).
			Where(entsql.NotNull(t.C(revision.FieldResult))).
			OrderBy(entsql.Desc(t.C(revision.FieldCreatedAt)), entsql.Desc(t.C(revision.FieldID))).Limit(1)
		s.Where(entsql.NotNull(s.C(revision.FieldResult))).Where(entsql.In(s.C(revision.FieldID), latest))
	}).Select(metadataFields()...).All(ctx)
	if err != nil {
		return nil, err
	}
	results := make(map[string][2]Result)
	for _, row := range rows {
		pair := results[row.LessonID]
		mode := 0
		if row.Race {
			mode = 1
		}
		pair[mode] = Result{At: row.CreatedAt, Digest: row.Digest, State: row.State, Race: row.Race}
		results[row.LessonID] = pair
	}
	return results, nil
}

package history

import (
	"context"
	"fmt"
	"slices"
	"time"

	"concurrency.camp/internal/ent"
	"concurrency.camp/internal/ent/mentorturn"
)

const MentorHeartbeat = 20 * time.Second

type MentorStore struct{ client *ent.Client }

type MentorTurn struct {
	ID        int    `json:"request_id"`
	SessionID string `json:"session_id"`
	LessonID  string `json:"lesson_id"`
	Question  string `json:"question"`
	Language  string `json:"language"`
	HintLevel int    `json:"hint_level"`
	Reply     string `json:"reply,omitempty"`
}

func OpenMentor(ctx context.Context, root string, mode OpenMode) (*MentorStore, error) {
	client, err := openRevisions(ctx, root, mode)
	if err != nil || client == nil {
		return nil, err
	}
	return &MentorStore{client}, nil
}

func (store *MentorStore) Close() error { return store.client.Close() }

// LastLessonID returns the most recently focused lesson, including closed sessions.
func (store *MentorStore) LastLessonID(ctx context.Context) (string, error) {
	id, err := store.client.MentorTurn.Query().Order(ent.Desc(mentorturn.FieldID)).
		Limit(1).Select(mentorturn.FieldLessonID).String(ctx)
	if ent.IsNotFound(err) {
		return "", nil
	}
	return id, err
}

func mentorTurn(row *ent.MentorTurn) MentorTurn {
	return MentorTurn{ID: row.ID, SessionID: row.SessionID, LessonID: row.LessonID,
		Question: row.Question, Language: string(row.Language), HintLevel: row.HintLevel, Reply: row.Reply}
}

func (store *MentorStore) Focus(ctx context.Context, sessionID, lessonID, question, language string, level int) (MentorTurn, error) {
	tx, err := store.client.Tx(ctx)
	if err != nil {
		return MentorTurn{}, err
	}
	defer tx.Rollback()
	if err := tx.MentorTurn.Update().Where(mentorturn.SessionID(sessionID), mentorturn.ActiveAtNotNil()).
		ClearActiveAt().SetFocused(false).Exec(ctx); err != nil {
		return MentorTurn{}, err
	}
	row, err := tx.MentorTurn.Create().SetSessionID(sessionID).SetLessonID(lessonID).SetQuestion(question).
		SetLanguage(mentorturn.Language(language)).SetHintLevel(level).SetFocused(true).SetActiveAt(time.Now().UTC()).Save(ctx)
	if err != nil {
		return MentorTurn{}, err
	}
	return mentorTurn(row), tx.Commit()
}

func (store *MentorStore) Leave(ctx context.Context, sessionID string) error {
	// The latest question carries the session heartbeat even in the catalog.
	return store.client.MentorTurn.Update().Where(mentorturn.SessionID(sessionID), mentorturn.Focused(true)).
		SetFocused(false).Exec(ctx)
}

func (store *MentorStore) EndSession(ctx context.Context, sessionID string) error {
	return store.client.MentorTurn.Update().Where(mentorturn.SessionID(sessionID), mentorturn.ActiveAtNotNil()).
		ClearActiveAt().SetFocused(false).Exec(ctx)
}

func (store *MentorStore) Heartbeat(ctx context.Context, sessionID string) error {
	return store.client.MentorTurn.Update().Where(mentorturn.SessionID(sessionID), mentorturn.ActiveAtNotNil()).
		SetActiveAt(time.Now().UTC()).Exec(ctx)
}

func (store *MentorStore) SetHint(ctx context.Context, id, level int) error {
	return store.client.MentorTurn.UpdateOneID(id).SetHintLevel(level).Exec(ctx)
}

func (store *MentorStore) Active(ctx context.Context, sessionID, lessonID string) ([]MentorTurn, error) {
	query := store.client.MentorTurn.Query().Where(mentorturn.Focused(true), mentorturn.ActiveAtGTE(leaseCutoff()))
	if sessionID != "" {
		query.Where(mentorturn.SessionID(sessionID))
	}
	if lessonID != "" {
		query.Where(mentorturn.LessonID(lessonID))
	}
	rows, err := query.Order(ent.Asc(mentorturn.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}
	turns := make([]MentorTurn, len(rows))
	for index, row := range rows {
		turns[index] = mentorTurn(row)
	}
	return turns, nil
}

func (store *MentorStore) Turn(ctx context.Context, id int) (MentorTurn, error) {
	row, err := store.client.MentorTurn.Get(ctx, id)
	if ent.IsNotFound(err) {
		return MentorTurn{}, fmt.Errorf("unknown mentor request %d", id)
	}
	if err != nil {
		return MentorTurn{}, err
	}
	return mentorTurn(row), nil
}

func (store *MentorStore) Reply(ctx context.Context, id int, text string) error {
	tx, err := store.client.Tx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	row, err := tx.MentorTurn.Get(ctx, id)
	if ent.IsNotFound(err) {
		return fmt.Errorf("unknown mentor request %d", id)
	}
	if err != nil {
		return err
	}
	if row.AnsweredAt != nil {
		if row.Reply == text {
			return nil
		}
		return fmt.Errorf("mentor request %d already has a different reply", id)
	}
	live, err := tx.MentorTurn.Query().Where(mentorturn.SessionID(row.SessionID), mentorturn.ActiveAtGTE(leaseCutoff())).Exist(ctx)
	if err != nil {
		return err
	}
	if !live {
		return fmt.Errorf("the TUI session for mentor request %d is offline", id)
	}
	if err := tx.MentorTurn.UpdateOneID(id).SetReply(text).SetAnsweredAt(time.Now().UTC()).Exec(ctx); err != nil {
		return err
	}
	return tx.Commit()
}

func leaseCutoff() time.Time { return time.Now().UTC().Add(-3 * MentorHeartbeat) }

func (store *MentorStore) Conversation(ctx context.Context, sessionID, lessonID string, limit int) ([]MentorTurn, error) {
	rows, err := store.client.MentorTurn.Query().Where(mentorturn.SessionID(sessionID), mentorturn.LessonID(lessonID), mentorturn.AnsweredAtNotNil()).
		Order(ent.Desc(mentorturn.FieldAnsweredAt), ent.Desc(mentorturn.FieldID)).Limit(limit).All(ctx)
	if err != nil {
		return nil, err
	}
	turns := make([]MentorTurn, len(rows))
	for index, row := range rows {
		turns[index] = mentorTurn(row)
	}
	slices.Reverse(turns)
	return turns, nil
}

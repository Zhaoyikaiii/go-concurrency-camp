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
	HintLevel int    `json:"hint_level"`
	Reply     string `json:"reply,omitempty"`
}

func OpenMentor(ctx context.Context, root string, create bool) (*MentorStore, error) {
	client, err := openRevisions(ctx, root, create)
	if err != nil || client == nil {
		return nil, err
	}
	return &MentorStore{client}, nil
}

func (store *MentorStore) Close() error { return store.client.Close() }

func mentorTurn(row *ent.MentorTurn) MentorTurn {
	return MentorTurn{row.ID, row.SessionID, row.LessonID, row.Question, row.HintLevel, row.Reply}
}

func (store *MentorStore) Focus(ctx context.Context, sessionID, lessonID, question string, level int) (MentorTurn, error) {
	tx, err := store.client.Tx(ctx)
	if err != nil {
		return MentorTurn{}, err
	}
	defer tx.Rollback()
	if err := tx.MentorTurn.Update().Where(mentorturn.SessionID(sessionID), mentorturn.ActiveAtNotNil()).
		ClearActiveAt().Exec(ctx); err != nil {
		return MentorTurn{}, err
	}
	row, err := tx.MentorTurn.Create().SetSessionID(sessionID).SetLessonID(lessonID).SetQuestion(question).
		SetHintLevel(level).SetActiveAt(time.Now()).Save(ctx)
	if err != nil {
		return MentorTurn{}, err
	}
	return mentorTurn(row), tx.Commit()
}

func (store *MentorStore) Leave(ctx context.Context, sessionID string) error {
	return store.client.MentorTurn.Update().Where(mentorturn.SessionID(sessionID), mentorturn.ActiveAtNotNil()).
		ClearActiveAt().Exec(ctx)
}

func (store *MentorStore) Heartbeat(ctx context.Context, sessionID string) error {
	return store.client.MentorTurn.Update().Where(mentorturn.SessionID(sessionID), mentorturn.ActiveAtNotNil()).
		SetActiveAt(time.Now()).Exec(ctx)
}

func (store *MentorStore) SetHint(ctx context.Context, id, level int) error {
	return store.client.MentorTurn.UpdateOneID(id).SetHintLevel(level).Exec(ctx)
}

func (store *MentorStore) Active(ctx context.Context, sessionID, lessonID string) ([]MentorTurn, error) {
	query := store.client.MentorTurn.Query().Where(mentorturn.ActiveAtGTE(time.Now().Add(-3 * MentorHeartbeat)))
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
	count, err := store.client.MentorTurn.Update().Where(mentorturn.ID(id), mentorturn.AnsweredAtIsNil()).
		SetReply(text).SetAnsweredAt(time.Now()).Save(ctx)
	if err != nil || count == 1 {
		return err
	}
	turn, err := store.Turn(ctx, id)
	if err == nil && turn.Reply != text {
		return fmt.Errorf("mentor request %d already has a different reply", id)
	}
	return err
}

func (store *MentorStore) RecordConversation(ctx context.Context, sessionID, lessonID, question, reply string) error {
	return store.client.MentorTurn.Create().SetSessionID(sessionID).SetLessonID(lessonID).
		SetQuestion(question).SetReply(reply).SetAnsweredAt(time.Now()).Exec(ctx)
}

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

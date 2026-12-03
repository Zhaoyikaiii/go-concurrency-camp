package campmcp

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/history"
	"concurrency.camp/internal/i18n"
	"concurrency.camp/internal/tutor"
	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type service struct {
	catalog  camp.Catalog
	mu       sync.Mutex
	catalogs map[string]camp.Catalog
}

type Selector struct {
	SessionID string `json:"session_id,omitempty" jsonschema:"mcp.input.sessionID"`
	LessonID  string `json:"lesson_id,omitempty" jsonschema:"mcp.input.lessonID"`
	RequestID int    `json:"request_id,omitempty" jsonschema:"mcp.input.selectRequest"`
}

type lessonContext struct {
	tutor.Snapshot
	SessionID      string          `json:"session_id,omitempty"`
	RequestID      int             `json:"request_id,omitempty"`
	Question       string          `json:"question,omitempty"`
	AlreadyReplied bool            `json:"already_replied,omitempty"`
	History        []tutor.Message `json:"history,omitempty"`
}

type askInput struct {
	Selector
	Question     string `json:"question,omitempty" jsonschema:"mcp.input.question"`
	AnswerSHA256 string `json:"answer_sha256,omitempty" jsonschema:"mcp.input.answerHash"`
}

type opinion struct {
	LessonID     string `json:"lesson_id"`
	RequestID    int    `json:"request_id,omitempty"`
	AnswerSHA256 string `json:"answer_sha256"`
	Advice       string `json:"advice"`
}

type replyInput struct {
	RequestID int    `json:"request_id" jsonschema:"mcp.input.replyRequest"`
	Text      string `json:"text" jsonschema:"mcp.input.replyText"`
}

type receipt struct {
	RequestID int    `json:"request_id"`
	Status    string `json:"status"`
}

func requestSchema[T any](language string) *jsonschema.Schema {
	schema, err := jsonschema.For[T](nil)
	if err != nil {
		panic(err)
	}
	// Input fields carry message keys in their jsonschema tags.
	for _, field := range schema.Properties {
		field.Description = i18n.TextIn(language, field.Description)
	}
	minID := float64(1)
	schema.Properties["request_id"].Minimum = &minID
	return schema
}

func NewServer(catalog camp.Catalog) *mcp.Server {
	language := catalog.Language
	srv := &service{catalog: catalog, catalogs: map[string]camp.Catalog{language: catalog}}
	server := mcp.NewServer(&mcp.Implementation{Name: "go-concurrency-camp", Version: "1.0.0"}, &mcp.ServerOptions{
		Instructions: i18n.TextIn(language, "mcp.instructions"),
	})
	local := false
	mcp.AddTool(server, &mcp.Tool{
		Name:        "camp_get_context",
		Description: i18n.TextIn(language, "mcp.tool.getContext"),
		InputSchema: requestSchema[Selector](language),
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &local},
	}, srv.getContext)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "camp_reply",
		Description: i18n.TextIn(language, "mcp.tool.reply"),
		InputSchema: requestSchema[replyInput](language),
		Annotations: &mcp.ToolAnnotations{IdempotentHint: true, DestructiveHint: &local, OpenWorldHint: &local},
	}, srv.reply)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "camp_ask_tutor",
		Description: i18n.TextIn(language, "mcp.tool.askTutor"),
		InputSchema: requestSchema[askInput](language),
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &local},
	}, srv.ask)
	return server
}

func (srv *service) getContext(ctx context.Context, _ *mcp.CallToolRequest, input Selector) (*mcp.CallToolResult, lessonContext, error) {
	state, err := srv.context(ctx, input)
	return nil, state, err
}

func (srv *service) context(ctx context.Context, input Selector) (lessonContext, error) {
	store, err := history.OpenMentor(ctx, srv.catalog.Root, history.ReadOnly)
	if err != nil {
		return lessonContext{}, err
	}
	if store != nil {
		defer store.Close()
	}
	turn, err := selectTurn(ctx, store, input)
	if err != nil {
		return lessonContext{}, err
	}
	state := lessonContext{SessionID: turn.SessionID, RequestID: turn.ID, Question: turn.Question, AlreadyReplied: turn.Reply != ""}
	if turn.ID != 0 {
		turns, err := store.Conversation(ctx, turn.SessionID, turn.LessonID, 3)
		if err != nil {
			return lessonContext{}, err
		}
		for _, previous := range turns {
			state.History = append(state.History, tutor.Message{Role: "user", Content: previous.Question}, tutor.Message{Role: "assistant", Content: previous.Reply})
		}
	}
	language := turn.Language
	if turn.ID == 0 {
		language, err = i18n.Preference(srv.catalog.Root)
		if err != nil {
			return lessonContext{}, err
		}
	}
	lesson, err := srv.lesson(turn.LessonID, language)
	if err == nil {
		state.Snapshot, err = tutor.ReadSnapshot(ctx, srv.catalog.Root, lesson, language, turn.HintLevel)
	}
	return state, err
}

func (srv *service) lesson(id, language string) (camp.Lesson, error) {
	srv.mu.Lock()
	defer srv.mu.Unlock()
	catalog, ok := srv.catalogs[language]
	if !ok {
		var err error
		catalog, err = srv.catalog.Reload(language)
		if err != nil {
			return camp.Lesson{}, err
		}
		srv.catalogs[language] = catalog
	}
	return catalog.Find(id)
}

func selectTurn(ctx context.Context, store *history.MentorStore, input Selector) (history.MentorTurn, error) {
	if input.RequestID != 0 {
		if input.RequestID < 0 || input.SessionID != "" || input.LessonID != "" {
			return history.MentorTurn{}, errors.New("use a positive request_id on its own")
		}
		if store == nil {
			return history.MentorTurn{}, fmt.Errorf("unknown mentor request %d", input.RequestID)
		}
		return store.Turn(ctx, input.RequestID)
	}
	lessonID := strings.ToUpper(strings.TrimSpace(input.LessonID))
	if store != nil {
		turns, err := store.Active(ctx, input.SessionID, lessonID)
		if err != nil {
			return history.MentorTurn{}, err
		}
		if len(turns) == 1 {
			return turns[0], nil
		}
		if len(turns) > 1 {
			var choices []string
			for _, turn := range turns {
				choices = append(choices, fmt.Sprintf("%s (%s)", turn.SessionID, turn.LessonID))
			}
			return history.MentorTurn{}, fmt.Errorf("multiple active TUIs, choose a session_id from %s", strings.Join(choices, ", "))
		}
	}
	if input.SessionID != "" {
		return history.MentorTurn{}, fmt.Errorf("no matching active lesson in session %q", input.SessionID)
	}
	if lessonID == "" {
		return history.MentorTurn{}, errors.New("open a lesson in the camp TUI or supply lesson_id")
	}
	return history.MentorTurn{LessonID: lessonID}, nil
}

func (srv *service) ask(ctx context.Context, _ *mcp.CallToolRequest, input askInput) (*mcp.CallToolResult, opinion, error) {
	client, err := tutor.FromEnv()
	if err != nil {
		return nil, opinion{}, err
	}
	state, err := srv.context(ctx, input.Selector)
	if err != nil {
		return nil, opinion{}, err
	}
	if input.AnswerSHA256 != "" && input.AnswerSHA256 != state.AnswerSHA256 {
		return nil, opinion{}, errors.New("the saved answer changed, call camp_get_context again")
	}
	question := strings.TrimSpace(input.Question)
	if question == "" {
		question = state.Question
	}
	if question == "" || len(question) > 1200 {
		return nil, opinion{}, errors.New("supply a question of 1 to 1200 UTF-8 bytes")
	}
	advice, err := client.GuideSnapshot(ctx, state.Snapshot, state.Question, question, state.History)
	return nil, opinion{state.LessonID, state.RequestID, state.AnswerSHA256, advice}, err
}

func (srv *service) reply(ctx context.Context, _ *mcp.CallToolRequest, input replyInput) (*mcp.CallToolResult, receipt, error) {
	text := strings.TrimSpace(camp.Plain(input.Text))
	if input.RequestID <= 0 || text == "" || len(text) > tutor.MaxReplyBytes {
		return nil, receipt{}, fmt.Errorf("supply a positive request_id and reply text of 1 to %d UTF-8 bytes", tutor.MaxReplyBytes)
	}
	store, err := history.OpenMentor(ctx, srv.catalog.Root, history.ReadWrite)
	if err != nil {
		return nil, receipt{}, err
	}
	if store == nil {
		return nil, receipt{}, fmt.Errorf("unknown mentor request %d", input.RequestID)
	}
	defer store.Close()
	return nil, receipt{RequestID: input.RequestID, Status: "queued"}, store.Reply(ctx, input.RequestID, text)
}

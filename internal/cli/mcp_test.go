package cli

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/history"
	"concurrency.camp/internal/i18n"
	"concurrency.camp/internal/tutor"
	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestCampMCPProcess(t *testing.T) {
	if os.Getenv("CAMP_TEST_MCP_PROCESS") != "1" {
		return
	}
	registry, err := camp.NewRegistry(camp.GoExercises())
	if err != nil {
		t.Fatal(err)
	}
	os.Exit(Main(t.Context(), registry, []string{"mcp"}, os.Stdin, os.Stdout, os.Stderr))
}

func startMCP(t *testing.T, root, model, provider string) *mcp.ClientSession {
	t.Helper()
	command := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestCampMCPProcess$")
	command.Dir = root
	// The MCP process can run in a different time zone from the TUI.
	command.Env = append(os.Environ(), "TZ=Asia/Kathmandu", "CAMP_TEST_MCP_PROCESS=1", "CAMP_AI_MODEL="+model, "CAMP_AI_BASE_URL="+provider, "CAMP_AI_KEY=test-key")
	command.Stderr = os.Stderr
	client := mcp.NewClient(&mcp.Implementation{Name: "camp-test", Version: "1"}, nil)
	session, err := client.Connect(t.Context(), &mcp.CommandTransport{Command: command}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { session.Close() })
	return session
}

func mcpCall(t *testing.T, session *mcp.ClientSession, name string, args map[string]any, wantError bool) string {
	t.Helper()
	result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil || result.IsError != wantError || len(result.Content) != 1 {
		t.Fatalf("%s: %+v, %v", name, result, err)
	}
	return result.Content[0].(*mcp.TextContent).Text
}

func mcpFixture(t *testing.T) (string, camp.Lesson) {
	t.Helper()
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "exercises"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"internal", "l1-01", "l1-02"} {
		if err := os.CopyFS(filepath.Join(root, "practice", dir), os.DirFS(filepath.Join("..", "..", "practice", dir))); err != nil {
			t.Fatal(err)
		}
	}
	module, err := os.ReadFile(filepath.Join("..", "..", "practice", "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "practice", "go.mod"), module, 0600); err != nil {
		t.Fatal(err)
	}
	catalog, err := camp.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	lesson, err := catalog.Find("L1-01")
	if err != nil {
		t.Fatal(err)
	}
	return root, lesson
}

func TestMCPStdioToolLanguage(t *testing.T) {
	root, _ := setupLanguageCLI(t)
	original := startMCP(t, root, "", "")
	if err := i18n.Set(root, "zh-CN"); err != nil {
		t.Fatal(err)
	}
	wantKeys := map[string]string{
		"instructions":                 "mcp.instructions",
		"camp_get_context":             "mcp.tool.getContext",
		"camp_get_context.session_id":  "mcp.input.sessionID",
		"camp_get_context.lesson_id":   "mcp.input.lessonID",
		"camp_get_context.request_id":  "mcp.input.selectRequest",
		"camp_ask_tutor":               "mcp.tool.askTutor",
		"camp_ask_tutor.session_id":    "mcp.input.sessionID",
		"camp_ask_tutor.lesson_id":     "mcp.input.lessonID",
		"camp_ask_tutor.request_id":    "mcp.input.selectRequest",
		"camp_ask_tutor.question":      "mcp.input.question",
		"camp_ask_tutor.answer_sha256": "mcp.input.answerHash",
		"camp_reply":                   "mcp.tool.reply",
		"camp_reply.request_id":        "mcp.input.replyRequest",
		"camp_reply.text":              "mcp.input.replyText",
	}
	for language, session := range map[string]*mcp.ClientSession{"en": original, "zh-CN": startMCP(t, root, "", "")} {
		t.Run(language, func(t *testing.T) {
			list, err := session.ListTools(t.Context(), nil)
			if err != nil {
				t.Fatal(err)
			}
			got := map[string]string{"instructions": session.InitializeResult().Instructions}
			for _, tool := range list.Tools {
				got[tool.Name] = tool.Description
				data, err := json.Marshal(tool.InputSchema)
				if err != nil {
					t.Fatal(err)
				}
				var schema jsonschema.Schema
				if err := json.Unmarshal(data, &schema); err != nil {
					t.Fatal(err)
				}
				id := schema.Properties["request_id"]
				if id == nil || id.Minimum == nil || *id.Minimum != 1 {
					t.Errorf("%s did not publish a positive request ID constraint", tool.Name)
				}
				for name, property := range schema.Properties {
					got[tool.Name+"."+name] = property.Description
				}
			}
			if len(got) != len(wantKeys) {
				t.Errorf("got %d descriptions, want %d", len(got), len(wantKeys))
			}
			for field, key := range wantKeys {
				if want := i18n.TextIn(language, key); want == key || got[field] != want {
					t.Errorf("%s: got %q, want %q", field, got[field], want)
				}
			}
		})
	}
}

func TestMCPStdioLessonTutorAndReply(t *testing.T) {
	root, lesson := mcpFixture(t)
	requests := make(chan []tutor.Message, 2)
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Model    string
			Messages []tutor.Message
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Model != "second-opinion" ||
			r.URL.Path != "/chat/completions" || r.Header.Get("Authorization") != "Bearer test-key" {
			t.Error("unexpected tutor request", err)
		}
		requests <- body.Messages
		advice := "Try one observable interleaving. " + strings.Repeat("练", 3000)
		json.NewEncoder(w).Encode(map[string]any{"choices": []map[string]tutor.Message{{"message": {Content: advice}}}})
	}))
	defer provider.Close()
	session := startMCP(t, root, "second-opinion", provider.URL)
	if msg := mcpCall(t, session, "camp_get_context", nil, true); !strings.Contains(msg, "lesson_id") {
		t.Fatal(msg)
	}
	type snapshot struct {
		tutor.Snapshot
		RequestID int             `json:"request_id"`
		History   []tutor.Message `json:"history"`
	}
	contextFor := func(args map[string]any) snapshot {
		t.Helper()
		var state snapshot
		if err := json.Unmarshal([]byte(mcpCall(t, session, "camp_get_context", args, false)), &state); err != nil {
			t.Fatal(err)
		}
		return state
	}
	initial := contextFor(map[string]any{"lesson_id": lesson.ID})
	if initial.RequestID != 0 || initial.Standard.State != "new" || !strings.Contains(initial.Answer, "CountBoth") ||
		strings.Contains(initial.Brief, lesson.Hints[2]) || initial.Title != lesson.Title {
		t.Fatal("unexpected standalone context", initial)
	}
	if _, err := os.Stat(filepath.Join(root, ".camp")); !os.IsNotExist(err) {
		t.Fatal("standalone context materialized an answer or database", err)
	}
	disabled := startMCP(t, root, "", provider.URL)
	if msg := mcpCall(t, disabled, "camp_ask_tutor", map[string]any{"lesson_id": lesson.ID, "question": "help"}, true); !strings.Contains(msg, "CAMP_AI_MODEL") {
		t.Fatal(msg)
	}
	store, err := history.OpenMentor(t.Context(), root, history.ReadWriteCreate)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	turn, err := store.Focus(t.Context(), "first", lesson.ID, "Why did it fail?", "en", 1)
	if err != nil {
		t.Fatal(err)
	}
	state := contextFor(nil)
	if state.RequestID != turn.ID || !slices.Equal(state.SeenHints, lesson.Hints[:1]) || !strings.Contains(state.Tests, "TestTwoSequences") {
		t.Fatal("missing active lesson data", state)
	}
	for _, id := range []int{0, -1} {
		args := map[string]any{"request_id": id}
		mcpCall(t, session, "camp_get_context", args, true)
		mcpCall(t, session, "camp_ask_tutor", args, true)
	}
	if len(requests) != 0 {
		t.Fatal("invalid selectors reached the tutor")
	}
	if err := os.WriteFile(filepath.Join(root, ".camp", "language"), []byte("zh-CN\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := contextFor(map[string]any{"lesson_id": "L1-02"}); got.Language != "zh-CN" || !strings.Contains(got.Brief, "本地任务") {
		t.Fatal("standalone context ignored the repository preference", got)
	}
	result, err := camp.Run(t.Context(), root, lesson, false)
	if err != nil || result.State != "red" || contextFor(nil).Standard.State != "red" {
		t.Fatal("expected a real failing grade", result, err)
	}
	if err := os.WriteFile(camp.AnswerPath(root, lesson), []byte("// saved after grading"), 0600); err != nil {
		t.Fatal(err)
	}
	changed := contextFor(nil)
	if changed.Standard.State != "changed" || changed.Standard.Output == "" || changed.Race.State != "new" || state.AnswerSHA256 == changed.AnswerSHA256 {
		t.Fatal("missing stale result", changed)
	}
	mcpCall(t, session, "camp_ask_tutor", map[string]any{"request_id": turn.ID, "answer_sha256": state.AnswerSHA256}, true)
	if _, err := store.Focus(t.Context(), "first", "L1-02", "Other question", "en", 0); err != nil {
		t.Fatal(err)
	}
	second, err := store.Focus(t.Context(), "second", lesson.ID, "第二个窗口", "zh-CN", 1)
	if err != nil {
		t.Fatal(err)
	}
	if msg := mcpCall(t, session, "camp_get_context", nil, true); !strings.Contains(msg, "first") || !strings.Contains(msg, "second") {
		t.Fatal("ambiguous focus", msg)
	}
	if got := contextFor(map[string]any{"session_id": "first"}); got.LessonID != "L1-02" || got.Language != "en" || !strings.Contains(got.Brief, "Local task") {
		t.Fatal(got)
	}
	pinned := map[string]any{"request_id": turn.ID}
	if got := contextFor(pinned); got.Language != "en" || got.Title != lesson.Title || !slices.Equal(got.SeenHints, lesson.Hints[:1]) {
		t.Fatal("pinned question changed language", got)
	}
	if got := contextFor(map[string]any{"session_id": "second"}); got.Language != "zh-CN" || got.Title == lesson.Title || slices.Equal(got.SeenHints, lesson.Hints[:1]) {
		t.Fatal("Chinese session lost its translated materials", got)
	}
	mcpCall(t, session, "camp_ask_tutor", map[string]any{"request_id": second.ID}, false)
	if sent := <-requests; !strings.Contains(sent[0].Content, "中文") {
		t.Fatal("Chinese question used the wrong system instruction", sent[0])
	}
	advice := mcpCall(t, session, "camp_ask_tutor", map[string]any{"request_id": turn.ID, "answer_sha256": changed.AnswerSHA256, "question": "Which observation?"}, false)
	if !strings.Contains(advice, "observable interleaving") || len(requests) != 1 {
		t.Fatal("second opinion failed", advice)
	}
	messages := <-requests
	if !strings.Contains(messages[0].Content, "Reply in English") {
		t.Fatal("English question used the wrong tutor instruction", messages[0])
	}
	payload := messages[len(messages)-1].Content
	for _, want := range []string{lesson.ID, "// saved after grading", "changed", "Why did it fail?", "Which observation?"} {
		if !strings.Contains(payload, want) {
			t.Fatal("second opinion missed", want)
		}
	}
	var opinion struct{ Advice string }
	if err := json.Unmarshal([]byte(advice), &opinion); err != nil || len(opinion.Advice) > tutor.MaxReplyBytes || !strings.HasSuffix(opinion.Advice, "…") {
		t.Fatalf("unexpected truncated advice (%d bytes): %v", len(opinion.Advice), err)
	}
	reply := map[string]any{"request_id": turn.ID, "text": opinion.Advice}
	if err := store.Leave(t.Context(), "first"); err != nil {
		t.Fatal(err)
	}
	receipt := mcpCall(t, session, "camp_reply", reply, false)
	var accepted struct{ Status string }
	if err := json.Unmarshal([]byte(receipt), &accepted); err != nil || accepted.Status != "queued" {
		t.Fatal("missing queue receipt for a TUI in the catalog", receipt, err)
	}
	if err := store.EndSession(t.Context(), "first"); err != nil {
		t.Fatal(err)
	}
	if retry := mcpCall(t, session, "camp_reply", reply, false); retry != receipt {
		t.Fatal("retry changed the original receipt", retry)
	}
	mcpCall(t, session, "camp_reply", map[string]any{"request_id": turn.ID, "text": "Overwrite"}, true)
	if got := contextFor(pinned); len(got.History) != 2 || got.History[1].Content != reply["text"] {
		t.Fatal("missing or duplicate reply", got.History)
	}
	if got := contextFor(map[string]any{"session_id": "second"}); len(got.History) != 0 {
		t.Fatal("reply reached another session", got.History)
	}
	if err := store.EndSession(t.Context(), "second"); err != nil {
		t.Fatal(err)
	}
	if got := mcpCall(t, session, "camp_reply", map[string]any{"request_id": second.ID, "text": "Too late"}, true); !strings.Contains(got, "offline") {
		t.Fatal("closed TUI accepted a new reply", got)
	}
	if got, err := store.Turn(t.Context(), second.ID); err != nil || got.Reply != "" {
		t.Fatal("offline reply was stored", got, err)
	}
	if err := os.WriteFile(filepath.Join(lesson.Dir, lesson.TestFile()), []byte("unverified"), 0600); err != nil {
		t.Fatal(err)
	}
	mcpCall(t, session, "camp_get_context", pinned, true)
	mcpCall(t, session, "camp_ask_tutor", pinned, true)
	if len(requests) != 0 {
		t.Fatal("unverified materials reached provider")
	}
	if err := os.WriteFile(filepath.Join(root, ".camp", "language"), []byte("fixture-setting"), 0600); err != nil {
		t.Fatal(err)
	}
	if msg := mcpCall(t, session, "camp_get_context", map[string]any{"lesson_id": "L1-02"}, true); strings.Contains(msg, "fixture-setting") || !strings.Contains(msg, "language setting") {
		t.Fatal("unexpected configuration error", msg)
	}
}

func TestMCPContextDoesNotInitializeDatabase(t *testing.T) {
	root, lesson := mcpFixture(t)
	state := filepath.Join(root, ".camp")
	if err := os.Mkdir(state, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(state, "answers.db")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	session := startMCP(t, root, "", "")
	mcpCall(t, session, "camp_get_context", map[string]any{"lesson_id": lesson.ID}, true)
	info, err := os.Stat(path)
	if err != nil || info.Size() != 0 {
		t.Fatalf("read-only context initialized the database: %v, %v", info, err)
	}
}

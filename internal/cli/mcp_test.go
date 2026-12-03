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
	"concurrency.camp/internal/tutor"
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
	command.Env = append(os.Environ(), "CAMP_TEST_MCP_PROCESS=1", "CAMP_AI_MODEL="+model, "CAMP_AI_BASE_URL="+provider, "CAMP_AI_KEY=test-key")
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
		w.Write([]byte(`{"choices":[{"message":{"content":"Try one observable interleaving."}}]}`))
	}))
	defer provider.Close()
	session := startMCP(t, root, "second-opinion", provider.URL)
	tools, err := session.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range tools.Tools {
		names = append(names, tool.Name)
	}
	slices.Sort(names)
	if !slices.Equal(names, []string{"camp_ask_tutor", "camp_get_context", "camp_reply"}) {
		t.Fatal(names)
	}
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
	store, err := history.OpenMentor(t.Context(), root, true)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	turn, err := store.Focus(t.Context(), "first", lesson.ID, "Why did it fail?", 1)
	if err != nil {
		t.Fatal(err)
	}
	state := contextFor(nil)
	if state.RequestID != turn.ID || !slices.Equal(state.SeenHints, lesson.Hints[:1]) || !strings.Contains(state.Tests, "TestTwoSequences") {
		t.Fatal("missing active lesson data", state)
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
	if _, err := store.Focus(t.Context(), "first", "L1-02", "Other question", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Focus(t.Context(), "second", lesson.ID, "Second window", 0); err != nil {
		t.Fatal(err)
	}
	if msg := mcpCall(t, session, "camp_get_context", nil, true); !strings.Contains(msg, "first") || !strings.Contains(msg, "second") {
		t.Fatal("ambiguous focus", msg)
	}
	if got := contextFor(map[string]any{"session_id": "first"}); got.LessonID != "L1-02" {
		t.Fatal(got)
	}
	pinned := map[string]any{"request_id": turn.ID}
	advice := mcpCall(t, session, "camp_ask_tutor", map[string]any{"request_id": turn.ID, "answer_sha256": changed.AnswerSHA256, "question": "Which observation?"}, false)
	if !strings.Contains(advice, "observable interleaving") || len(requests) != 1 {
		t.Fatal("second opinion failed", advice)
	}
	messages := <-requests
	payload := messages[len(messages)-1].Content
	for _, want := range []string{lesson.ID, "// saved after grading", "changed", "Why did it fail?", "Which observation?"} {
		if !strings.Contains(payload, want) {
			t.Fatal("second opinion missed", want)
		}
	}
	reply := map[string]any{"request_id": turn.ID, "text": "Compare both runs."}
	mcpCall(t, session, "camp_reply", reply, false)
	mcpCall(t, session, "camp_reply", reply, false)
	mcpCall(t, session, "camp_reply", map[string]any{"request_id": turn.ID, "text": "Overwrite"}, true)
	if got := contextFor(pinned); len(got.History) != 2 || got.History[1].Content != reply["text"] {
		t.Fatal("missing or duplicate reply", got.History)
	}
	if got := contextFor(map[string]any{"session_id": "second"}); len(got.History) != 0 {
		t.Fatal("reply reached another session", got.History)
	}
	if err := os.WriteFile(filepath.Join(lesson.Dir, lesson.TestFile()), []byte("unverified"), 0600); err != nil {
		t.Fatal(err)
	}
	mcpCall(t, session, "camp_get_context", pinned, true)
	mcpCall(t, session, "camp_ask_tutor", pinned, true)
	if len(requests) != 0 {
		t.Fatal("unverified materials reached provider")
	}
}

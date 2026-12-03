package tui

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/ide"
	"concurrency.camp/internal/tutor"
	tea "github.com/charmbracelet/bubbletea"
)

func press(m *ui, runes string) tea.Cmd {
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(runes)})
	return cmd
}
func special(m *ui, key tea.KeyType) tea.Cmd {
	_, cmd := m.Update(tea.KeyMsg{Type: key})
	return cmd
}
func TestLessonNavigationAndHints(t *testing.T) {
	t.Setenv("CAMP_AI_MODEL", "")
	c, l := fixture(t)
	other := l
	other.ID, other.Tier = "L2-01", 2
	other.Title = "共享计数器"
	c.Lessons = append(c.Lessons, other)
	m := newUI(context.Background(), c, c.Root)
	press(m, "2")
	if len(m.rows) != 1 || m.rows[0].ID != other.ID {
		t.Fatal("level filter")
	}
	special(m, tea.KeyEsc)
	press(m, "/")
	press(m, other.Title)
	special(m, tea.KeyEnter)
	if len(m.rows) != 1 || m.rows[0].ID != other.ID {
		t.Fatal("text filter")
	}
	special(m, tea.KeyEnter)
	press(m, "h")
	press(m, "h")
	if !strings.Contains(m.View(), "2/3") || strings.Contains(m.View(), "3/3") {
		t.Fatal(m.View())
	}
	special(m, tea.KeyEsc)
	special(m, tea.KeyEsc)
	special(m, tea.KeyEnter)
	if m.hints[l.ID] != 0 || m.lesson.ID != l.ID {
		t.Fatal("leaked hints or wrong selection")
	}
	for _, race := range []bool{false, true} {
		result := camp.Result{State: "green", Digest: "old submission", At: time.Now(), Race: race, Output: map[bool]string{false: "normal-output", true: "race-output"}[race]}
		writeLegacyResult(t, c.Root, l, result)
	}
	press(m, "]")
	if !strings.Contains(m.View(), "race-output") {
		t.Fatal(m.View())
	}
	press(m, "[")
	if !strings.Contains(m.View(), "normal-output") {
		t.Fatal(m.View())
	}
	run := press(m, "t")
	if run == nil {
		t.Fatal("missing test command")
	}
	m.Update(run())
	if m.results[0].State != "red" {
		t.Fatal("expected a new submission with a failing test", m.message)
	}
	workfile, err := camp.EnsureAnswer(m.ctx, c.Root, l)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, workfile, "package exercise\n")
	special(m, tea.KeyEsc)
	if m.results[0].State != "changed" || !strings.Contains(m.View(), "已改待测") {
		t.Fatal(m.View())
	}
	special(m, tea.KeyEnter)
	press(m, "a")
	if m.editing != "ask" || !strings.Contains(m.View(), "打开提问草稿") {
		t.Fatal("missing Zed draft prompt", m.View())
	}
	press(m, "如何等待？")
	if cmd := special(m, tea.KeyEsc); cmd != nil || m.input != "" || m.editing != "" {
		t.Fatal("cancelled Zed draft")
	}
	press(m, "h")
	if m.hints[l.ID] != 1 {
		t.Fatal("offline hint unavailable")
	}
}

func TestTutorConversationStaysWithItsLesson(t *testing.T) {
	c, l := fixture(t)
	other := copyLesson(t, c.Root, "l2-01")
	c.Lessons = append(c.Lessons, other)
	type request struct {
		Model    string
		Messages []tutor.Message
	}
	calls := make(chan request, 3)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer local-key" {
			t.Errorf("unexpected request to %s", r.URL.Path)
		}
		var p request
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			t.Error(err)
		}
		calls <- p
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"观察阻塞在哪一行。"}}]}`))
	}))
	defer server.Close()
	t.Setenv("CAMP_AI_MODEL", "local-test")
	t.Setenv("CAMP_AI_BASE_URL", server.URL+"/v1")
	t.Setenv("CAMP_AI_KEY", "local-key")
	m := newUI(context.Background(), c, c.Root)
	m.open(l)
	ask := func(q string) request {
		t.Helper()
		press(m, "a")
		press(m, q)
		cmd := special(m, tea.KeyEnter)
		if cmd == nil {
			t.Fatal("no AI command", m.message)
		}
		m.Update(cmd())
		if m.busy != "" || !strings.Contains(m.View(), "观察阻塞") {
			t.Fatal(m.View())
		}
		select {
		case p := <-calls:
			return p
		default:
			t.Fatal("missing request")
			return request{}
		}
	}
	first := ask("第一问")
	if first.Model != "local-test" || len(first.Messages) != 2 {
		t.Fatal(first)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(first.Messages[1].Content), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["题号"] != l.ID || !strings.Contains(payload["实现"].(string), "answer for l1-01") || !strings.Contains(payload["测试"].(string), "TestTwoSequences") || payload["学员问题"] != "第一问" {
		t.Fatalf("bad lesson payload %v", payload)
	}
	second := ask("继续问")
	if len(second.Messages) != 4 || second.Messages[1] != (tutor.Message{Role: "user", Content: "第一问"}) || second.Messages[2].Role != "assistant" {
		t.Fatal(second.Messages)
	}
	m.open(other)
	third := ask("另一个问题")
	if len(third.Messages) != 2 || strings.Contains(third.Messages[1].Content, "第一问") || strings.Contains(third.Messages[1].Content, "answer for l1-01") {
		t.Fatal(third.Messages)
	}
}

func TestHistoryRestoreRequiresConfirmationAndPreservesWork(t *testing.T) {
	c, l := fixture(t)
	ctx := context.Background()
	m := newUI(ctx, c, c.Root)
	m.open(l)
	path, err := camp.EnsureAnswer(ctx, c.Root, l)
	if err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(filepath.Join(l.Dir, "exercise.go"))
	if err != nil {
		t.Fatal(err)
	}
	first := "package exercise\n// first answer\n"
	draft := "package exercise\n// work in progress\n"
	writeFile(t, path, first)
	press(m, "s")
	writeFile(t, path, draft)
	// Relaunching must use the recorded answer and retain the working draft.
	m = newUI(ctx, c, c.Root)
	m.open(l)
	press(m, "H")
	if m.versions == nil || len(m.versions.rows) == 0 {
		t.Fatal("missing persisted history", m.View())
	}
	special(m, tea.KeyEnter)
	if !strings.Contains(m.View(), "first answer") || !strings.Contains(m.View(), "只读") {
		t.Fatal(m.View())
	}
	press(m, "R")
	if !strings.Contains(m.View(), "y 确认") {
		t.Fatal(m.View())
	}
	press(m, "n")
	if data, err := os.ReadFile(path); err != nil || string(data) != draft {
		t.Fatal("cancelling restore changed the working file", err)
	}
	press(m, "R")
	press(m, "y")
	if data, err := os.ReadFile(path); err != nil || string(data) != first {
		t.Fatal("restore did not load the selected answer", m.message, err)
	}
	if data, err := os.ReadFile(filepath.Join(l.Dir, "exercise.go")); err != nil || string(data) != string(original) {
		t.Fatal("restore modified the exercise template", err)
	}
	foundDraft := false
	for _, row := range m.versions.rows {
		r, err := camp.GetRevision(ctx, c.Root, l.ID, row.ID)
		if err != nil {
			t.Fatal(err)
		}
		foundDraft = foundDraft || string(r.Source) == draft
	}
	if !foundDraft {
		t.Fatal("unsaved draft missing from history after restore")
	}
}

func TestHistoryShowsSourceAndOutputFromTheSameRun(t *testing.T) {
	c, l := fixture(t)
	ctx := context.Background()
	path, err := camp.EnsureAnswer(ctx, c.Root, l)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, path, "package exercise\n// tested answer\ntype =\n")
	result, err := camp.Run(ctx, c.Root, l, false)
	if err != nil || result.State != "red" {
		t.Fatalf("test run: %+v, %v", result, err)
	}
	writeFile(t, path, "package exercise\n// later draft\n")
	m := newUI(ctx, c, c.Root)
	m.open(l)
	press(m, "H")
	if !strings.Contains(m.View(), "验题") || !strings.Contains(m.View(), "红灯") {
		t.Fatal(m.View())
	}
	special(m, tea.KeyEnter)
	if !strings.Contains(m.View(), "tested answer") || m.reader == nil || !strings.Contains(m.reader.text, result.Output) || strings.Contains(m.reader.text, "later draft") {
		t.Fatal(m.View())
	}
}

type testAgent struct {
	dir   string
	draft ide.Draft
}

func (a *testAgent) Name() string { return "测试导师" }

func (a *testAgent) OpenDraft(_ context.Context, dir string, draft ide.Draft) error {
	a.dir, a.draft = dir, draft
	return nil
}

func TestAgentReceivesOnlyTheStudyWorkspace(t *testing.T) {
	t.Setenv("CAMP_AI_MODEL", "")
	tmp := t.TempDir()
	t.Setenv("TEMP", tmp)
	t.Setenv("TMPDIR", tmp)
	c, l := fixture(t)
	m := newUI(context.Background(), c, c.Root)
	m.open(l)
	agent := &testAgent{}
	m.ide.Agent = agent
	press(m, "a")
	press(m, "如何验证？")
	cmd := special(m, tea.KeyEnter)
	if cmd == nil {
		t.Fatal(m.View())
	}
	m.Update(cmd())
	if agent.dir == "" || agent.dir == c.Root || agent.dir == l.Dir || agent.draft.LessonID != l.ID || agent.draft.Question != "如何验证？" {
		t.Fatal("incorrect agent draft or workspace", agent, m.message)
	}
	workfile := camp.AnswerPath(c.Root, l)
	workingInfo, err := os.Stat(workfile)
	if err != nil {
		t.Fatal(err)
	}
	studyInfo, err := os.Stat(filepath.Join(agent.dir, "exercise.go"))
	if err != nil || os.SameFile(workingInfo, studyInfo) {
		t.Fatal("the agent should receive an independent copy", err)
	}
}

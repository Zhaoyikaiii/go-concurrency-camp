package camp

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
	c, l := fixture(t)
	other := l
	other.ID = "L2-01"
	other.Title = "共享计数器"
	c.Lessons = append(c.Lessons, other)
	m := newUI(context.Background(), c, c.Root)
	press(m, "2")
	if len(m.rows) != 1 || m.rows[0].ID != other.ID {
		t.Fatal("level filter")
	}
	special(m, tea.KeyEsc)
	press(m, "/")
	press(m, "计数器")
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
	digest, err := fingerprint(l)
	if err != nil {
		t.Fatal(err)
	}
	for _, race := range []bool{false, true} {
		result := Result{State: "green", Digest: digest, At: time.Now(), Race: race, Output: map[bool]string{false: "normal-output", true: "race-output"}[race]}
		if err := save(c.Root, l, result); err != nil {
			t.Fatal(err)
		}
	}
	press(m, "]")
	if !strings.Contains(m.View(), "race-output") {
		t.Fatal(m.View())
	}
	press(m, "[")
	if !strings.Contains(m.View(), "normal-output") {
		t.Fatal(m.View())
	}
	writeFile(t, filepath.Join(l.Dir, "exercise.go"), "package exercise\n")
	special(m, tea.KeyEsc)
	if !strings.Contains(m.View(), "已改待测") {
		t.Fatal(m.View())
	}
	t.Setenv("CAMP_AI_MODEL", "")
	special(m, tea.KeyEnter)
	press(m, "a")
	if !strings.Contains(m.message, "CAMP_AI_MODEL") || m.editing != "" {
		t.Fatal("missing configuration feedback")
	}
	press(m, "h")
	if m.hints[l.ID] != 1 {
		t.Fatal("offline hint unavailable")
	}
}

func TestTutorConversationStaysWithItsLesson(t *testing.T) {
	c, l := fixture(t)
	other := l
	other.ID = "L2-01"
	other.Dir = filepath.Join(c.Root, "practice", "l2-01")
	if err := os.MkdirAll(other.Dir, 0755); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"exercise.go", "exercise_test.go"} {
		writeFile(t, filepath.Join(other.Dir, file), "package exercise\n// second-lesson-only")
	}
	c.Lessons = append(c.Lessons, other)
	type request struct {
		Model    string
		Messages []chatMessage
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
	if payload["题号"] != l.ID || !strings.Contains(payload["实现"].(string), "func Next") || !strings.Contains(payload["测试"].(string), "TestNext") || payload["学员问题"] != "第一问" {
		t.Fatalf("bad lesson payload %v", payload)
	}
	second := ask("继续问")
	if len(second.Messages) != 4 || second.Messages[1] != (chatMessage{"user", "第一问"}) || second.Messages[2].Role != "assistant" {
		t.Fatal(second.Messages)
	}
	m.open(other)
	third := ask("另一个问题")
	if len(third.Messages) != 2 || strings.Contains(third.Messages[1].Content, "第一问") || strings.Contains(third.Messages[1].Content, "func Next") {
		t.Fatal(third.Messages)
	}
}

func TestTutorConfigAndErrors(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "ambient-secret")
	t.Setenv("CAMP_AI_KEY", "")
	t.Setenv("CAMP_AI_MODEL", "local-test")
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("ambient provider key was forwarded")
		}
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer s.Close()
	t.Setenv("CAMP_AI_BASE_URL", s.URL)
	tutor, err := TutorFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	_, l := fixture(t)
	_, err = tutor.Guide(context.Background(), l, Result{}, 1, "怎么开始", nil)
	if err == nil || !strings.Contains(err.Error(), "401") {
		t.Fatalf("unexpected feedback: %v", err)
	}
	t.Setenv("CAMP_AI_BASE_URL", "http://example.org/v1")
	if _, err := TutorFromEnv(); err == nil {
		t.Fatal("remote cleartext accepted")
	}
}

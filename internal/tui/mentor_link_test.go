package tui

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/tutor"
	tea "github.com/charmbracelet/bubbletea"
)

func TestMCPFocusAndRepliesFollowOriginalQuestion(t *testing.T) {
	catalog, first := fixture(t)
	second := copyLesson(t, catalog.Root, "l1-02")
	catalog.Lessons = append(catalog.Lessons, second)
	model := newUI(t.Context(), catalog, catalog.Root)
	disconnect, err := model.connectMentor()
	if err != nil {
		t.Fatal(err)
	}
	defer disconnect()
	store := model.link.store
	model.open(first)
	press(model, "h")
	press(model, "a")
	press(model, "e")
	press(model, "Could the workers overlap?")
	special(model, tea.KeyEnter)
	turn := model.link.current
	if turn.HintLevel != 1 || turn.Question != "Could the workers overlap?" || !strings.Contains(model.View(), "MCP question #") {
		t.Fatal(turn, model.View())
	}
	special(model, tea.KeyEsc)
	special(model, tea.KeyEsc)
	if active, err := store.Active(t.Context(), model.link.session, ""); err != nil || len(active) != 0 {
		t.Fatal("catalog still advertises old lesson", active, err)
	}
	model.open(second)
	if err := store.Reply(t.Context(), turn.ID, "Watch the first callback."); err != nil {
		t.Fatal(err)
	}
	model.Update(model.pollMentor()())
	if len(model.history[second.ID]) != 0 {
		t.Fatal("reply appeared on the wrong lesson")
	}
	model.open(first)
	model.Update(model.pollMentor()())
	model.tab = 2
	if !strings.Contains(model.View(), "Watch the first callback.") {
		t.Fatal(model.View())
	}
	press(model, "a")
	model.copyPrompt = func(context.Context, string) (string, error) { return "Copied", nil }
	copyPrompt := press(model, "c")
	if err := store.Reply(t.Context(), model.link.current.ID, "Try another run."); err != nil {
		t.Fatal(err)
	}
	model.Update(model.pollMentor()())
	if model.mentor == nil || len(model.history[first.ID]) != 4 {
		t.Fatal("reply should reach history while the tutor page is busy")
	}
	model.Update(copyPrompt())
	model.Update(model.pollMentor()())
	if model.mentor != nil || !strings.Contains(model.View(), "Try another run.") || len(model.history[first.ID]) != 4 {
		t.Fatal(model.View())
	}
}

func TestDirectTutorAndMCPSharePublishedQuestion(t *testing.T) {
	catalog, lesson := fixture(t)
	requests := make(chan string, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Messages []tutor.Message }
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body.Messages) == 0 {
			t.Error("invalid tutor request", err)
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		requests <- body.Messages[len(body.Messages)-1].Content
		w.Write([]byte(`{"choices":[{"message":{"content":"Compare both runs."}}]}`))
	}))
	defer server.Close()
	t.Setenv("CAMP_AI_MODEL", "local-test")
	t.Setenv("CAMP_AI_BASE_URL", server.URL)
	model := newUI(t.Context(), catalog, catalog.Root)
	disconnect, err := model.connectMentor()
	if err != nil {
		t.Fatal(err)
	}
	defer disconnect()
	model.open(lesson)
	store := model.link.store
	model.openMentor()
	send := special(model, tea.KeyEnter)
	model.Update(send())
	<-requests
	id := model.link.current.ID
	turn, err := store.Turn(t.Context(), id)
	if err != nil || turn.Reply != "Compare both runs." {
		t.Fatalf("direct response for request %d: %+v, %v", id, turn, err)
	}
	if err := store.Reply(t.Context(), id, turn.Reply); err != nil {
		t.Fatal("retrying the same answer", err)
	}
	if err := store.Reply(t.Context(), id, "Different answer"); err == nil {
		t.Fatal("replaced the direct response")
	}
	writeFile(t, camp.AnswerPath(catalog.Root, lesson), "package exercise\n// revised answer\n")
	model.openMentor()
	send = special(model, tea.KeyEnter)
	if send == nil || model.link.current.ID == id {
		t.Fatal("sending the revised answer reused the answered request")
	}
	model.Update(send())
	if payload := <-requests; !strings.Contains(payload, "revised answer") {
		t.Fatal("tutor did not receive the revised answer", payload)
	}
	result, err := camp.Run(t.Context(), catalog.Root, lesson, false)
	if err != nil || result.State != "red" {
		t.Fatal("expected a recorded failing grade", result, err)
	}
	model.openMentor()
	send = special(model, tea.KeyEnter)
	if send == nil {
		t.Fatal("sending after grading reused the previous reply")
	}
	model.Update(send())
	if payload := <-requests; !strings.Contains(payload, camp.Label(result)) {
		t.Fatal("tutor did not receive the new grade", payload)
	}

	model.openMentor()
	model.setMentorQuestion("What next?")
	send = special(model, tea.KeyEnter)
	if err := store.Reply(t.Context(), model.link.current.ID, "First from MCP."); err != nil {
		t.Fatal(err)
	}
	model.Update(send())
	model.Update(model.pollMentor()())
	history := model.history[lesson.ID]
	if len(history) != 8 || history[7].Content != "First from MCP." || model.mentor != nil {
		t.Fatal("the winning response was not delivered exactly once", history)
	}
}

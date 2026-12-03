package tutor

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"concurrency.camp/internal/ide"
)

type unavailableAgent struct{ received bool }

func (a *unavailableAgent) Name() string { return "test agent" }
func (a *unavailableAgent) OpenDraft(_ context.Context, _ ide.Draft) error {
	a.received = true
	return errors.New("launch failed")
}

func TestDraftPropagatesErrorsAndRejectsModifiedTests(t *testing.T) {
	root, l := lessonFixture(t)
	agent := &unavailableAgent{}
	if err := OpenDraft(context.Background(), agent, root, l, "q"); err == nil || !agent.received {
		t.Fatalf("expected the launcher's error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(l.Dir, l.TestFile()), []byte("modified test"), 0600); err != nil {
		t.Fatal(err)
	}
	agent.received = false
	if err := OpenDraft(context.Background(), agent, root, l, "q"); err == nil || agent.received {
		t.Fatal("modified tests reached the agent", err)
	}
}

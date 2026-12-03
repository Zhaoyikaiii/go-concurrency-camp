package tutor

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"concurrency.camp/internal/ide"
)

type unavailableAgent struct{ dir string }

func (a *unavailableAgent) Name() string { return "test agent" }
func (a *unavailableAgent) OpenDraft(_ context.Context, dir string, _ ide.Draft) error {
	a.dir = dir
	return errors.New("launch failed")
}

func TestFailedDraftLeavesNoStudyWorkspace(t *testing.T) {
	root, l := lessonFixture(t)
	tmp := t.TempDir()
	t.Setenv("TEMP", tmp)
	t.Setenv("TMPDIR", tmp)
	agent := &unavailableAgent{}
	if err := OpenDraft(context.Background(), agent, root, l, "q"); err == nil || agent.dir == "" {
		t.Fatalf("expected agent to fail with a prepared workspace: %v", err)
	}
	if _, err := os.Stat(agent.dir); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("launch failure left a workspace", err)
	}
	if err := os.WriteFile(filepath.Join(l.Dir, l.TestFile()), []byte("modified test"), 0600); err != nil {
		t.Fatal(err)
	}
	agent.dir = ""
	if err := OpenDraft(context.Background(), agent, root, l, "q"); err == nil || agent.dir != "" {
		t.Fatal("modified tests reached the agent", err)
	}
	dirs, err := filepath.Glob(filepath.Join(tmp, "camp-study-*"))
	if err != nil || len(dirs) != 0 {
		t.Fatal("unexpected study workspace after validation", dirs, err)
	}
}

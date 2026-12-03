package tutor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"concurrency.camp/internal/camp"
)

func TestPrepareDraftUsesWorkingAnswerAndRejectsModifiedTests(t *testing.T) {
	root, l := lessonFixture(t)
	answer, err := camp.EnsureAnswer(t.Context(), root, l)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(answer, []byte("// unsent answer"), 0600); err != nil {
		t.Fatal(err)
	}
	draft, err := PrepareDraft(t.Context(), root, l, "question")
	if err != nil || draft.Question != "question" || !strings.Contains(draft.Prompt(), "// unsent answer") {
		t.Fatalf("missing question or current answer: %+v, %v", draft, err)
	}
	if err := os.WriteFile(filepath.Join(l.Dir, l.TestFile()), []byte("modified test"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := PrepareDraft(t.Context(), root, l, "question"); err == nil {
		t.Fatal("draft accepted modified tests")
	}
}

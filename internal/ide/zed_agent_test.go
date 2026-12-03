package ide

import (
	"context"
	"net/url"
	"strings"
	"testing"
)

func TestZedAgentURL(t *testing.T) {
	lesson := Draft{LessonID: "L1-01", Title: "等待 & 计数"}
	question := "如何判断 up + down 都已结束？\n#1 & 100%"
	lesson.Question = question
	lesson.Materials = [3]string{"README.md", "exercise.go", "exercise_test.go"}
	const folder = "camp-study-L1-01-12345"
	u, err := url.Parse(draftURL(folder, lesson))
	if err != nil {
		t.Fatal(err)
	}
	params := u.Query()
	if !strings.HasPrefix(params.Get("prompt"), "本次辅导目录："+folder+"\n") {
		t.Errorf("expected the target workspace on the draft's first line")
	}
	if u.Scheme != "zed" || u.Host != "agent" || u.Fragment != "" || len(params) != 1 {
		t.Fatalf("unexpected agent URL: %v", u)
	}
	for _, want := range []string{lesson.LessonID, lesson.Title, "README.md", "exercise.go", "exercise_test.go", question} {
		if !strings.Contains(params.Get("prompt"), want) {
			t.Errorf("draft missing %q", want)
		}
	}
}

func TestZedAgentMissingLauncher(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	t.Setenv("LOCALAPPDATA", t.TempDir())
	t.Setenv("CAMP_EDITOR", "code")
	err := Configured("").Agent.OpenDraft(context.Background(), t.TempDir(), Draft{})
	if err == nil || !strings.Contains(err.Error(), "CAMP_AI_MODEL") {
		t.Fatalf("expected Zed setup guidance, got %v", err)
	}
}

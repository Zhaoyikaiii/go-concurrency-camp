package ide

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestZedAgentURL(t *testing.T) {
	lesson := Draft{LessonID: "L1-01", Title: "等待 & 计数"}
	question := "如何判断 up + down 都已结束？\n#1 & 100%"
	lesson.Question = question
	lesson.Materials = [3]Material{{"README.md", "题面"}, {"exercise.go", "current disk answer"}, {"exercise_test.go", "verified criteria"}}
	u, err := url.Parse(draftURL(lesson))
	if err != nil {
		t.Fatal(err)
	}
	params := u.Query()
	if got := params.Get("prompt"); got != lesson.Prompt() {
		t.Fatal("the editor and clipboard prompts differ")
	}
	if u.Scheme != "zed" || u.Host != "agent" || u.Fragment != "" || len(params) != 1 {
		t.Fatalf("unexpected agent URL: %v", u)
	}
	for _, want := range []string{lesson.LessonID, lesson.Title, "README.md", "题面", "exercise.go", "current disk answer", "verified criteria", question} {
		if !strings.Contains(params.Get("prompt"), want) {
			t.Errorf("draft missing %q", want)
		}
	}
}

func TestZedDraftFitsRelayWithUnicodeMaterials(t *testing.T) {
	text := strings.Repeat("学🧑", 8000)
	m := Material{text, text}
	d := Draft{LessonID: text, Title: text, Question: text, Materials: [3]Material{m, m, m}}
	raw := draftURL(d)
	u, err := url.Parse(raw)
	if err != nil || len(raw) > 16000 {
		t.Fatalf("invalid draft: %d encoded bytes, %v", len(raw), err)
	}
	if prompt := u.Query().Get("prompt"); !utf8.ValidString(prompt) || !strings.Contains(prompt, "…") {
		t.Fatal("expected valid, visibly truncated excerpts")
	}
}

// Run the test executable as a recording stand-in for the Zed CLI.
func TestMain(m *testing.M) {
	if log := os.Getenv("CAMP_TEST_ZED_ARGS"); log != "" {
		if len(os.Args) == 2 && os.Args[1] == "--version" {
			fmt.Println(os.Getenv("CAMP_TEST_CODE_VERSION"))
			return
		}
		f, err := os.OpenFile(log, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
		if err != nil {
			panic(err)
		}
		fmt.Fprintln(f, strings.Join(os.Args[1:], "\t"))
		if err := f.Close(); err != nil {
			panic(err)
		}
		return
	}
	os.Exit(m.Run())
}

func TestZedOpensOnlyTheAgentLink(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(t.TempDir(), "launcher.log")
	t.Setenv("CAMP_TEST_ZED_ARGS", log)
	z := localZed{localEditor{name: exe}}
	d := Draft{LessonID: "L1-01", Question: "下一步？"}
	if err := z.OpenDraft(t.Context(), d); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(log)
	if err != nil || strings.TrimSpace(string(got)) != draftURL(d) {
		t.Fatalf("expected a single URI invocation, got %q (%v)", got, err)
	}
}

func TestZedAgentMissingLauncher(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	t.Setenv("LOCALAPPDATA", t.TempDir())
	t.Setenv("CAMP_EDITOR", "zed")
	err := Configured("").Agent.OpenDraft(context.Background(), Draft{})
	if err == nil || !strings.Contains(err.Error(), "CAMP_AI_MODEL") {
		t.Fatalf("expected Zed setup guidance, got %v", err)
	}
}

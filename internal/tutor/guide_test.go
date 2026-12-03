package tutor

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"concurrency.camp/internal/camp"
)

func lessonFixture(t *testing.T) (string, camp.Lesson) {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "practice", "l1-01")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	l := camp.Lesson{ID: "L1-01", Title: "练习", Dir: dir}
	for _, name := range []string{l.BriefFile(), l.TestFile()} {
		data, err := os.ReadFile(filepath.Join("..", "..", "practice", "l1-01", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, l.AnswerFile()), []byte("// fixture answer"), 0600); err != nil {
		t.Fatal(err)
	}
	return root, l
}

func TestGuideSendsVerifiedReferencesAndTheSelectedHint(t *testing.T) {
	root, l := lessonFixture(t)
	requests := make(chan []Message, 3)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Messages []Message }
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		requests <- body.Messages
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"next question"}}]}`))
	}))
	defer server.Close()
	client := Client{baseURL: server.URL, model: "test", httpClient: server.Client()}
	ask := func() error {
		_, err := client.Guide(context.Background(), root, l, camp.Result{}, 3, "怎么验证？", nil)
		return err
	}
	var payload map[string]any
	for _, tc := range []struct {
		hints    []string
		selected string
	}{{nil, ""}, {[]string{"先阅读验收条件"}, "先阅读验收条件"}} {
		l.Hints = tc.hints
		if err := ask(); err != nil {
			t.Fatal(err)
		}
		messages := <-requests
		if len(messages) != 2 {
			t.Fatal(messages)
		}
		if err := json.Unmarshal([]byte(messages[1].Content), &payload); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(messages[0].Content, "Reply in English") || payload["hint_level"] != float64(len(l.Hints)) || payload["current_hint"] != tc.selected || payload["implementation"] != "// fixture answer" {
			t.Fatal("unexpected lesson data", payload)
		}
	}
	for _, reference := range []struct{ name, key string }{{l.BriefFile(), "task"}, {l.TestFile(), "tests"}} {
		path := filepath.Join(l.Dir, reference.name)
		data, err := os.ReadFile(path)
		if err != nil || payload[reference.key] != string(data) {
			t.Fatal("wrong material", reference.key, err)
		}
		if err := os.WriteFile(path, []byte("modified reference"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := ask(); err == nil || !strings.Contains(err.Error(), reference.name) || len(requests) != 0 {
			t.Fatal("unexpected request with a modified reference", reference.name, err)
		}
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestOutputExcerptRetainsFirstAndLastDiagnostics(t *testing.T) {
	out := "first\n" + strings.Repeat("中", 5000) + "last assertion\n"
	excerpt := outputExcerpt(out)
	if len(excerpt) >= len(out) || !utf8.ValidString(excerpt) || !strings.HasPrefix(excerpt, "first") || !strings.HasSuffix(excerpt, "last assertion\n") {
		t.Fatal("invalid excerpt or missing diagnostics")
	}
}

func TestSnapshotRequiresRegularAnswerFiles(t *testing.T) {
	for _, source := range []string{"starter", "working"} {
		t.Run(source, func(t *testing.T) {
			root, lesson := lessonFixture(t)
			path := filepath.Join(lesson.Dir, lesson.AnswerFile())
			if source == "working" {
				path = camp.AnswerPath(root, lesson)
				if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
					t.Fatal(err)
				}
			} else if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(lesson.BriefFile(), path); err != nil {
				t.Skipf("symlink unavailable: %v", err)
			}
			if _, err := ReadSnapshot(t.Context(), root, lesson, "en", 0); err == nil || !strings.Contains(err.Error(), "regular file") {
				t.Fatalf("expected a regular-file error for the %s answer, got %v", source, err)
			}
		})
	}
}

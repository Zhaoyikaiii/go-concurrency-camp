package tutor

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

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
	client, err := FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.complete(context.Background(), []Message{{Role: "user", Content: "test"}})
	if err == nil || !strings.Contains(err.Error(), "401") {
		t.Fatalf("unexpected feedback: %v", err)
	}
	t.Setenv("CAMP_AI_BASE_URL", "http://example.org/v1")
	if _, err := FromEnv(); err == nil {
		t.Fatal("remote cleartext accepted")
	}
}

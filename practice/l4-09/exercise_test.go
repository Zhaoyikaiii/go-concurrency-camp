package exercise

import (
	"context"
	"net/http/httptest"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestCanceledRequest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		begun := make(chan struct{})
		handler := Handler(func(c context.Context) (string, error) {
			close(begun)
			<-c.Done()
			return "stale", c.Err()
		})
		req := httptest.NewRequest("GET", "/", nil).WithContext(ctx)
		w := httptest.NewRecorder()
		done := check.Run(func() { handler.ServeHTTP(w, req) })
		<-begun
		cancel()
		<-done
		check.Equal(t, w.Body.String(), "")
	})
}

func TestSuccess(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := httptest.NewRecorder()
		Handler(func(context.Context) (string, error) { return "hello", nil }).ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
		check.Equal(t, w.Body.String(), "hello")
	})
}

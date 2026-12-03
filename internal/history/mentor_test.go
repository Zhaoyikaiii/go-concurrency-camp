package history

import (
	"sync"
	"testing"
	"time"
)

func TestMentorLeaseAndConcurrentDelivery(t *testing.T) {
	store, err := OpenMentor(t.Context(), t.TempDir(), ReadWriteCreate)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	turn, err := store.Focus(t.Context(), "one", "L1-01", "first question", "en", 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.client.MentorTurn.UpdateOneID(turn.ID).SetActiveAt(time.Now().UTC().Add(-4 * MentorHeartbeat)).Exec(t.Context()); err != nil {
		t.Fatal(err)
	}
	if active, err := store.Active(t.Context(), "", ""); err != nil || len(active) != 0 {
		t.Fatal("stale session advertised", active, err)
	}
	if err := store.Reply(t.Context(), turn.ID, "expired"); err == nil {
		t.Fatal("queued a reply after the session heartbeat expired")
	}
	if err := store.Heartbeat(t.Context(), "one"); err != nil {
		t.Fatal(err)
	}
	if active, err := store.Active(t.Context(), "one", ""); err != nil || len(active) != 1 {
		t.Fatal("live session missing", active, err)
	}
	next, err := store.Focus(t.Context(), "one", "L1-01", "follow-up", "en", 1)
	if err != nil {
		t.Fatal(err)
	}
	var workers sync.WaitGroup
	for range 4 {
		workers.Go(func() {
			if err := store.Reply(t.Context(), next.ID, "second reply"); err != nil {
				t.Error(err)
			}
		})
	}
	workers.Wait()
	if err := store.Leave(t.Context(), "one"); err != nil {
		t.Fatal(err)
	}
	if err := store.Heartbeat(t.Context(), "one"); err != nil {
		t.Fatal(err)
	}
	if active, err := store.Active(t.Context(), "one", ""); err != nil || len(active) != 0 {
		t.Fatal("catalog heartbeat advertised an exercise", active, err)
	}
	if err := store.Reply(t.Context(), turn.ID, "late first reply"); err != nil {
		t.Fatal(err)
	}
	turns, err := store.Conversation(t.Context(), "one", "L1-01", 2)
	if err != nil || len(turns) != 2 || turns[0].ID != next.ID || turns[1].ID != turn.ID {
		t.Fatal("lost late reply or duplicated a retry", turns, err)
	}
}

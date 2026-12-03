package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestMajorityHandoff(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := NewHall()
		h.Queue(0)
		check.True(t, h.TryEnter(0), "先到者可入")
		h.Queue(0)
		for range 3 {
			h.Queue(1)
		}
		check.True(t, !h.TryEnter(0) && !h.TryEnter(1), "应先排空当前组")
		h.Leave(0)
		check.True(t, h.TryEnter(1), "多数方获得使用权")
	})
}

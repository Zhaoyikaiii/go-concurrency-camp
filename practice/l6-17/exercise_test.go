package exercise

import (
	"strings"
	"sync"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestSafeLoads(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := NewBoat()
		var log check.Log[byte]
		var wg sync.WaitGroup
		for _, k := range []byte("AAABBBAB") {
			wg.Go(func() { b.Board(k, func() { log.Add(k) }, func() { log.Add('|') }) })
		}
		wg.Wait()
		parts := strings.Split(string(log.Values()), "|")
		check.Equal(t, len(parts), 3)
		check.Equal(t, parts[2], "")
		for _, group := range parts[:2] {
			a := strings.Count(group, "A")
			check.True(t, len(group) == 4 && (a == 0 || a == 2 || a == 4), "船员配比或登船边界错误")
		}
	})
}

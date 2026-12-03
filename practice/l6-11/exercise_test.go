package exercise

import (
	"strings"
	"sync"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestMoleculeBoundaries(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := NewWater()
		var log check.Log[byte]
		var wg sync.WaitGroup
		for _, r := range "OOOOHHHHHHHH" {
			wg.Go(func() {
				if r == 'O' {
					w.O(func() { log.Add('O') })
				} else {
					w.H(func() { log.Add('H') })
				}
			})
		}
		wg.Wait()
		out := string(log.Values())
		check.Equal(t, len(out), 12)
		for i := 0; i < len(out); i += 3 {
			check.Equal(t, strings.Count(out[i:i+3], "H"), 2)
		}
	})
}

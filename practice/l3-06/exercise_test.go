package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestUnicodeAndEmpty(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		check.Equal(t, Frequency([]string{"Øa7", "øA本", "φ!"}), map[rune]int{'ø': 2, 'a': 2, '本': 1, 'φ': 1})
		check.Equal(t, len(Frequency(nil)), 0)
	})
}

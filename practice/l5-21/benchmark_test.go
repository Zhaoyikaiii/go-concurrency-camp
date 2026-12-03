package exercise

import (
	"strconv"
	"testing"
)

func BenchmarkPing(b *testing.B) {
	for _, rounds := range []int{1, 64, 1024} {
		b.Run("rounds="+strconv.Itoa(rounds), func(b *testing.B) {
			b.ReportAllocs()
			var exchanges int
			for b.Loop() {
				Ping(rounds, func() { exchanges++ })
			}
			b.ReportMetric(float64(exchanges)/float64(b.N), "rounds/op")
		})
	}
}

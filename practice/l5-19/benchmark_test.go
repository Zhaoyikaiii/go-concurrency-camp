package exercise

import (
	"strconv"
	"testing"
)

func BenchmarkRows(b *testing.B) {
	const width, height = 192, 128
	pixel := func(x, y int) int {
		v := (x + 1) * (y + 1)
		for range 64 {
			v = (v*31 + x - y) & 0xffff
		}
		return v
	}
	for _, workers := range []int{1, 2, 4, 8} {
		b.Run("workers="+strconv.Itoa(workers), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				Rows(width, height, workers, pixel)
			}
		})
	}
}

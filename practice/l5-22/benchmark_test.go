package exercise

import (
	"strconv"
	"testing"
)

func BenchmarkMultiply(b *testing.B) {
	for _, size := range []int{16, 64, 128} {
		a := make([][]int, size)
		for i := range a {
			a[i] = make([]int, size)
			for j := range a[i] {
				a[i][j] = (i + j) % 7
			}
		}
		b.Run("size="+strconv.Itoa(size), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				Multiply(a, a)
			}
		})
	}
}

package exercise

import (
	"strconv"
	"testing"
)

func BenchmarkStages(b *testing.B) {
	for _, stages := range []int{1, 16, 256} {
		b.Run("stages="+strconv.Itoa(stages), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				Stages(stages, 0)
			}
		})
	}
}

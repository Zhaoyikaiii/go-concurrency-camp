package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestStockAndPair(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m := NewMatcher()
		for range 2 {
			_, ok := m.Offer('A')
			check.True(t, !ok, "同类不能配对")
		}
		v, ok := m.Offer('B')
		check.True(t, ok && v == 'C', "A+B 应唤醒 C")
		v, ok = m.Offer('C')
		check.True(t, ok && v == 'B', "第二份 A 也应被保留")
	})
}

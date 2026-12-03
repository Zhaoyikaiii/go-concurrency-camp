package exercise

import (
	"bytes"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestRetentionPolicy(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := NewPool(1024)
		small := p.Get()
		small.WriteString("hello")
		check.True(t, p.Put(small), "小缓冲可归还")
		big := new(bytes.Buffer)
		big.Grow(4096)
		check.True(t, !p.Put(big), "过大缓冲不应留在池中")
		check.Equal(t, p.Get().Len(), 0)
	})
}

package exercise

import (
	"bytes"
	"strings"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestReadableProfile(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var buf bytes.Buffer
		ran := false
		err := Capture(&buf, func() {
			ran = true
			ch := make(chan int)
			go func() { ch <- 1 }()
			<-ch
		})
		check.Equal(t, err, nil)
		check.True(t, ran && strings.Contains(buf.String(), "contention"), "需要执行工作并输出真实 block profile")
	})
}

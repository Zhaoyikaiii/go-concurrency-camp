package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestCompatibility(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var l TryRW
		check.True(t, l.TryRead() && l.TryRead() && !l.TryWrite(), "多个读者可以共存")
		l.EndRead()
		check.True(t, !l.TryWrite(), "仍有读者")
		l.EndRead()
		check.True(t, l.TryWrite() && !l.TryWrite() && !l.TryRead(), "写者必须独占")
		l.EndWrite()
		check.True(t, l.TryRead(), "释放后可读")
		l.EndRead()
	})
}

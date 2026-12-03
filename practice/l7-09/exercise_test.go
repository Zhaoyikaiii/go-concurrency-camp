package exercise

import (
	"crypto/md5"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestOutOfOrderReads(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		late := make(chan struct{})
		early := make(chan struct{})
		done := check.Async(func() [md5.Size]byte {
			return Fingerprint([]string{"z", "a"}, func(p string) []byte {
				if p == "a" {
					<-late
				} else {
					close(early)
				}
				return []byte(p)
			})
		})
		<-early
		close(late)
		a, z := md5.Sum([]byte("a")), md5.Sum([]byte("z"))
		check.Equal(t, <-done, md5.Sum(append(a[:], z[:]...)))
		check.Equal(t, Fingerprint(nil, nil), md5.Sum(nil))
	})
}

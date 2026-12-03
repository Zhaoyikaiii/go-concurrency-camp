package exercise

import (
	"slices"
	"testing"
	"testing/fstest"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestRecursiveMatches(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tree := fstest.MapFS{"a": {Data: []byte("find")}, "sub/b": {Data: []byte("find twice find")}, "sub/c": {Data: []byte{}}}
		got, err := Grep(tree, "find")
		check.Equal(t, err, nil)
		slices.Sort(got)
		check.Equal(t, got, []string{"a", "sub/b"})
	})
}

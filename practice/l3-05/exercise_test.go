package exercise

import (
	"testing"
	"testing/fstest"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestSortPaths(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tree := fstest.MapFS{"z/log.txt": {}, "a/log.txt": {}, "readme": {Data: []byte("log")}}
		got, err := FindName(tree, "log")
		check.Equal(t, err, nil)
		check.Equal(t, got, []string{"a/log.txt", "z/log.txt"})
	})
}

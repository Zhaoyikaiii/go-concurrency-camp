package exercise

import (
	"slices"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestWorkersDiscoverMoreDirectories(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tree := map[string][][]string{".": {{"a", "b"}, {}}, "a": {{"a/c"}, {"a/f"}}, "b": {{"a/c"}, {"b/f"}}, "a/c": {{}, {"a/c/g"}}}
		started := make(chan string, 2)
		release := make(chan struct{})
		var seen check.Log[string]
		done := check.Async(func() []string {
			return Walk(".", 2, func(p string) ([]string, []string) {
				seen.Add(p)
				if p == "a" || p == "b" {
					started <- p
					<-release
				}
				return tree[p][0], tree[p][1]
			})
		})
		one, two := <-started, <-started
		close(release)
		check.True(t, one != two, "两个目录应同时枚举")
		check.Equal(t, <-done, []string{"a/c/g", "a/f", "b/f"})
		got := seen.Values()
		slices.Sort(got)
		check.Equal(t, got, []string{".", "a", "a/c", "b"})
	})
}

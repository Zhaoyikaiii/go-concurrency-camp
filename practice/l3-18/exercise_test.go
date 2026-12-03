package exercise

import (
	"slices"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestCyclesAndDepth(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		graph := map[string][]string{"a": {"b", "c", "a"}, "b": {"x"}, "c": {"x"}, "x": {"far"}}
		var log check.Log[string]
		got := Crawl("a", 2, func(s string) []string {
			log.Add(s)
			return graph[s]
		})
		slices.Sort(got)
		check.Equal(t, got, []string{"a", "b", "c", "x"})
		seen := log.Values()
		slices.Sort(seen)
		check.Equal(t, seen, got)
	})
}

func TestShallowPathWins(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		graph := map[string][]string{"a": {"b", "z"}, "b": {"c"}, "c": {"x"}, "z": {"x"}, "x": {"y"}}
		got := Crawl("a", 3, func(s string) []string { return graph[s] })
		slices.Sort(got)
		check.Equal(t, got, []string{"a", "b", "c", "x", "y", "z"})
	})
}

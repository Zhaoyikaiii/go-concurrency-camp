# L7-12 Fetch ranked news and cache the results

Fetch story details concurrently, filter out entries unsuitable for display, and collect the first N suitable stories in ranking order. Refresh the results page when its cache expires.

## Local task

News.Top returns the titles of the first n valid items in the supplied ranking. An empty title means an invalid item. Cache lookups by ID, including invalid items, until fetch time plus ttl. The tests supply the current time and the backend.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/07-projects-and-labs.md#l7-12)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Invalid entries still occupy positions in the original ranking. Filter before taking the first N.
2. An empty cached title can be a cache hit.
3. Compare the supplied time with each ID's expiration time, and keep result arrival order distinct from ranking.

# L3-18 Crawl a cyclic link graph

Traverse the Tour's fake Fetcher concurrently and fetch each URL at most once. Then implement GoPL 8.6's maximum hop count, counting the start as depth 0.

## Local task

Crawl traverses an injected adjacency lookup concurrently starting at depth 0. Return nodes visited within maxDepth and fetch each node at most once.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/03-pipelines-and-workers.md#l3-18)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. If a longer path reaches a node first, might that use up its remaining depth?
2. Draw two paths of different lengths to x, with y just beyond x.
3. Advance one level at a time, or track node discovery separately from the depth remaining for expansion.

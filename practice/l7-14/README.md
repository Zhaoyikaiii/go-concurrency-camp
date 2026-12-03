# L7-14 Repair a concurrent LRU cache

Protect the cache index, eviction order, and slow database lookup path so concurrent hits and evictions update state correctly.

## Local task

Implement a concurrency-safe LRU with a fixed positive capacity. Put inserts or updates an entry. A successful Get moves it to most recently used. When capacity is exceeded, evict only the least recently used entry.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/07-projects-and-labs.md#l7-14)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Draw the recency order after each access.
2. A successful Get writes to the recency order too.
3. Update the index and eviction order as one state change.

# L3-15 Sort four partitions and merge

Divide integers into four partitions, sort each in a separate goroutine and merge into one sorted result.

## Local task

SortFour sorts four partitions and merges them into an independent sorted slice. Handle inputs with fewer than four elements.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/03-pipelines-and-workers.md#l3-15)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Where will you assign the remainder?
2. Draw the partition boundaries for lengths 1, 3 and 5.
3. Completion order of the parallel sorts must not affect comparisons during the merge.

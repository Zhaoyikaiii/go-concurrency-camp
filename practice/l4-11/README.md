# L4-11 Stop a partitioned search on the first match

Divide an unsorted slice of integers among goroutines. Watch both the overall timeout and the signal that a match was found.

## Local task

Find searches partitions for target with n>=1. Return true on a match, false on normal exhaustion, and the context error on cancellation.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/04-cancellation-and-limits.md#l4-11)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. What event can stop all the searchers?
2. Place the target in the last partition, then try a context cancelled before the call.
3. Distinguish finding a match, exhausting the input, and external cancellation.

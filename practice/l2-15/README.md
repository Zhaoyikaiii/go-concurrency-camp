# L2-15 A bounded blocking queue

Implement enqueue, dequeue and size queries. Wait for space when full and for an element when empty. Recreate the platform's concurrent interface in Go.

## Local task

Bounded is a FIFO with capacity at least one. Put waits when full and Get waits when empty.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/02-shared-state.md#l2-15)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Who can proceed after a dequeue?
2. Schedule two writers in turn against a queue of capacity one.
3. Represent the empty and full wait conditions separately.

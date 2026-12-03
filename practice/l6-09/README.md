# L6-09 Extend a spinlock into a counting semaphore

Use an atomic counter to coordinate callers competing for several permits. Acquisition must never drive the available count below zero.

## Local task

Implement TryAcquire, Acquire, and Release for SpinSemaphore with an atomic counter. TryAcquire may take a permit only when the balance is positive.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/06-synchronization-puzzles.md#l6-09)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Can reading the count and then separately decrementing it prevent overdrawing?
2. Have several callers compete for the last permit.
3. Check the balance and decrement it in the same conditional update.

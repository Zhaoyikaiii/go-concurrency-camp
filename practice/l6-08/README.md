# L6-08 Build a spinlock and TryLock with atomics

Implement Lock and Unlock with an atomic boolean, then add TryLock, which makes only one attempt.

## Local task

Implement a SpinLock with atomics and make its zero value ready to use. TryLock must fail immediately when the lock is held.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/06-synchronization-puzzles.md#l6-08)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Which step in the transition from free to held needs to be atomic?
2. Make two consecutive attempts from the same goroutine.
3. Distinguish a single acquisition attempt from a loop that waits for the lock.

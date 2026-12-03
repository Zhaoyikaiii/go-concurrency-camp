# L6-02 A reader-writer lock with nonblocking acquisition

Extend a reader-writer lock of your own with TryWriteLock and TryReadLock. Both methods must return immediately.

## Local task

Make the zero value of TryRW usable. TryRead and TryWrite each make one attempt. A caller that succeeds must call the corresponding release method.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/06-synchronization-puzzles.md#l6-02)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Which lock ownership states do you need to distinguish?
2. As two readers exit one at a time, try to acquire the write lock after each exit.
3. Check availability and record successful acquisition in one indivisible step.

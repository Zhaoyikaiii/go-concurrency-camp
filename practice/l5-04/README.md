# L5-04 Taking a second read lock while a writer waits

A reader holds an RLock and calls code that takes another RLock. A writer is already queued. Trace that execution order.

## Local task

ReadState.Read passes the current value to a callback. It must be possible to update the value from within the callback and read from the same instance again. Write safely replaces the integer value.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/05-debugging-and-measurement.md#l5-04)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Can a callback invoke an operation that needs the write lock?
2. Wait for a writer to finish inside the first read callback.
3. Decide where to release the lock between taking a snapshot and calling user code.

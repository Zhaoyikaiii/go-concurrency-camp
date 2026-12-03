# L5-03 Locking the same mutex twice in a call chain

Trace the calls from A to B to C. Mark where the mutex is held and who can release it before C starts.

## Local task

Chain has a call sequence A → B → C. Run must protect the entire update, keeping the three events from each invocation together and avoiding recursive acquisition of the same lock.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/05-debugging-and-measurement.md#l5-03)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Which caller holds the lock, and which inner functions already run under its protection?
2. Draw the A → B → C call chain and mark the lock state along each edge.
3. Give the public entry point and the internal methods that run with the lock held distinct responsibilities.

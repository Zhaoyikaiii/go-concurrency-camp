# L2-02 Accumulate with atomic operations

Implement concurrent addition and reads of one integer. Synchronize every access the same way.

## Local task

Use sync/atomic to implement a zero-value-ready Total. Add accepts negative numbers. Load returns the current total.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/02-shared-state.md#l2-02)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Is addition a single operation or a read, a modification and a write?
2. Interleave positive and negative updates after calculating the expected sum serially.
3. Every read and write of the counter field must use atomic operations.

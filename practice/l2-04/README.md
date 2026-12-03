# L2-04 Count events and take independent snapshots

Count events by key. Snapshot returns a table of counts that the caller may modify.

## Local task

Stats is ready to use at its zero value. Inc increments a key. Snapshot returns an independent copy that the caller can modify freely.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/02-shared-state.md#l2-04)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Who owns the returned map after the lock is released?
2. Modify an old snapshot, then read the current counts.
3. Keep the entire snapshot copy within a consistent interval.

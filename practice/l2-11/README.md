# L2-11 Remember initialization failures

Implement Lazy.Get so later calls reuse both the value and the error from the first load.

## Local task

Lazy takes a loader that can fail and returns a concurrency-safe Get closure. Retain both the value and the error from the first call.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/02-shared-state.md#l2-11)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Is an error part of the initialization result?
2. Replace the loader with one that always fails.
3. Ensure every caller reads the same pair after the first load returns.

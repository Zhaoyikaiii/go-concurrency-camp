# L2-06 Use the zero value of sync.Map

Use sync.Map to store and retrieve keys written by several goroutines. Explain whether the original Chinese quiz program calling Len compiles.

## Local task

Use sync.Map to implement a zero-value-ready Registry with Put, Get and Delete. Return (0,false) for missing keys.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/02-shared-state.md#l2-06)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. How do you distinguish a missing key from one with value zero?
2. Overwrite the same key several times, then delete it.
3. Check both return values from Load before deciding when to assert the type.

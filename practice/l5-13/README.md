# L5-13 An accidentally shared error variable

In the file-writing example from the Go race detector documentation, find both goroutines' accesses to the same err variable. Rewrite each error-handling path.

## Local task

WriteBoth writes concurrently to two io.Writer values. Return a separate error for each writer, in input order.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/05-debugging-and-measurement.md#l5-13)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Which write owns the err used inside the closure?
2. Make the two writes finish in reverse order and return different errors.
3. Keep a separate local result for each operation.

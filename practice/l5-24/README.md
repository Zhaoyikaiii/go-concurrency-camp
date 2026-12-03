# L5-24 Diagnosing a shared countdown

A reader displays the seconds remaining while a background goroutine decrements the same variable. Find the missing synchronization between them.

## Local task

Countdown emits the initial value, followed by the remaining value after each tick, and closes at zero. It ends early if ticks is closed.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/05-debugging-and-measurement.md#l5-24)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Do the reader and the goroutine decrementing the count need to share a mutable integer?
2. Send two ticks manually and observe each value.
3. Make one goroutine responsible for the countdown state.

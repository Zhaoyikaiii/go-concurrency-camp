# L5-15 Recognizing abandoned senders

Read only the first result from a group of goroutines, then stop consuming. Trace where the remaining senders can get stuck.

## Local task

FirstResult starts one or more functions concurrently and returns the first value it receives. Slower functions must be able to finish and exit after the caller has moved on.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/05-debugging-and-measurement.md#l5-15)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Who receives the values from the tasks that finish later?
2. Hold slow tasks until after the function returns.
3. Give late senders a path to completion.

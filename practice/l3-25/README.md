# L3-25 Log values as they pass through

Write a Print stage that logs and forwards each element, retaining its original type. Add a terminal Drain that only consumes to the end.

## Local task

Tap logs each value before forwarding it downstream and closes its output. Drain ignores values until normal completion or context cancellation.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/03-pipelines-and-workers.md#l3-25)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. How can you distinguish end of input from a temporary lack of data?
2. Run an empty stream, then cancel a stream that never closes.
3. The terminal stage also needs to check the receive's ok flag.

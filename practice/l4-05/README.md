# L4-05 Combine completion signals

Close a combined output when any input channel becomes readable or closes. Define what happens for zero or one input.

## Local task

Any closes the output when any input becomes readable or closes. With no inputs, return nil so select can disable this case.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/04-cancellation-and-limits.md#l4-05)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. After one input wins, how do the goroutines watching the others exit?
2. Close only the last input and leave the others silent.
3. Use a shared completion signal or wait for all inputs in a single place.

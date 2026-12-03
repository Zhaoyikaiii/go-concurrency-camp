# L1-06 Relay messages with directional channels

Split the work into generator, relay and receiver functions. Use channel direction in parameters and return types to express each function's permissions.

## Local task

Relay forwards from a receive-only input to a send-only output in order and closes the output when the input ends.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/01-goroutines-and-channels.md#l1-06)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Which operations does each parameter allow?
2. Write a caller that declares its sending endpoint as send-only.
3. When the input is drained, let the final sender close the output.

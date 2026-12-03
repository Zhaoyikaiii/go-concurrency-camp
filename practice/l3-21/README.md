# L3-21 Flatten a channel of channels

Implement bridge to forward each inner stream in arrival order to a single output.

## Local task

Bridge flattens a channel of channels in order. Cancellation can interrupt waiting for the outer stream, an inner stream or a consumer.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/03-pipelines-and-workers.md#l3-21)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. How long might either of the nested reads wait?
2. Make the current inner stream never send a value, then cancel.
3. Inspect every operation that can block.

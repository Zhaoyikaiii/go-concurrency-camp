# L3-09 Merge multiple inputs into one output

Implement Merge to forward messages from any number of input channels to one output. Close the output after every input ends.

## Local task

Merge forwards all inputs concurrently, retaining order within each input. Close the output when all are drained. Support zero inputs.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/03-pipelines-and-workers.md#l3-09)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Can a slow first input block a ready second input?
2. Send only on the last input and leave the others open.
3. When several forwarders share an output, designate one closer.

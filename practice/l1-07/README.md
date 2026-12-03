# L1-07 Return a generator's output

Design a function that returns a receive-only channel. The caller can start ranging over it immediately and the producer ends the stream.

## Local task

Generate takes any number of integers and immediately returns a receive-only channel. Produce every value in the original order in the background.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/01-goroutines-and-channels.md#l1-07)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Can the generator block before its reader receives the return value?
2. Call Generate() with no arguments and range directly over its result.
3. Give one owner responsibility for every send and the final close.

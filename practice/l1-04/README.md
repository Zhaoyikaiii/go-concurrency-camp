# L1-04 Find the exact buffer capacity

Send N numbers from one goroutine before reading them back. Vary the buffer capacity and identify the first send that must wait for a reader.

## Local task

Fill writes to the caller's buffered channel in order and returns after the final write. The caller retains ownership of out.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/01-goroutines-and-channels.md#l1-04)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Which write first exceeds the available space?
2. Pause reads at the third write, then read exactly one value.
3. Let the buffer determine when to wait. An unbounded background task changes when Fill returns.

# L5-11 Which write does an unbuffered handshake make visible?

In the original exercise, the worker updates a variable before receiving a signal. The main goroutine reads the variable after its send completes. Draw the ordering under the Go memory model.

## Local task

In Publish, the worker calls write. The main goroutine calls read once it knows the write is complete. Establish the ordering through message passing.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/05-debugging-and-measurement.md#l5-11)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Which write must happen before the read?
2. Delay the writer by one virtual second relative to the reader.
3. Draw a path from the write through the synchronization events to the read.

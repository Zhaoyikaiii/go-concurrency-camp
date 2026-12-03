# L5-02 One nil channel, three operations

Predict what happens when you send to, receive from, or close a nil channel. Consider when a goroutine's arguments are evaluated relative to a later assignment.

## Local task

TryRead is a nonblocking diagnostic probe. Return one of four states: nil, waiting, closed, or value. Return a received element only in the value state.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/05-debugging-and-measurement.md#l5-02)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. A nil channel and an empty, open channel can both block. How can you distinguish them?
2. Compare each of those channels with one that has been closed.
3. Check the channel value, whether a receive is ready, and the receive operation's ok result.

# L1-02 Return a sum through a channel

Have a goroutine add two integers and send the sum to its caller over an unbuffered channel.

## Local task

Sum immediately returns an unbuffered, receive-only channel. In the background, send the integer sum once and close the channel.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/01-goroutines-and-channels.md#l1-02)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. When can the caller begin receiving?
2. If Sum sends before returning, who can receive on the unbuffered channel?
3. Return the receiving end from the function that creates the channel. Put the send and close in one background task.

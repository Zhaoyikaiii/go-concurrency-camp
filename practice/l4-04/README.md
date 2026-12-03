# L4-04 Build a cancellable relay

Implement orDone to forward arbitrary input to a caller. Respond to cancellation while waiting for either input or an output reader.

## Local task

Relay(ctx,in) can be cancelled while waiting to receive or send. Forward all input when the stream ends normally.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/04-cancellation-and-limits.md#l4-04)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Where are the two places the relay can block?
2. Stall the receive step and the delivery step in separate tests.
3. Both waits need access to the same cancellation signal.

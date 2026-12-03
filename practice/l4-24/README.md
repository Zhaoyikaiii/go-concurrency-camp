# L4-24 Offer blocking and nonblocking buffer writes

Give one FIFO buffer Put(ctx), TryPut, and Get(ctx). On a full buffer, Put waits and TryPut rejects immediately.

## Local task

Buffer.TryPut fails immediately when full. Put waits for space or cancellation. Get takes the oldest value or returns a cancellation error.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/04-cancellation-and-limits.md#l4-24)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. What does each write method promise when the same buffer is full?
2. Cancel a waiting Put and then read the original value.
3. Distinguish a request waiting for admission from a value already inserted.

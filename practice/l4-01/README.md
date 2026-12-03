# L4-01 Set a deadline for receiving

Implement a receive with a timeout, then receive repeatedly until an absolute deadline.

## Local task

ReceiveUntil collects input until the channel closes or the absolute deadline expires. Incoming values do not extend the deadline.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/04-cancellation-and-limits.md#l4-01)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Does the deadline apply to each value or the whole call?
2. Send twice before the deadline and check when the call returns.
3. Calculate the remaining time from the same absolute deadline.

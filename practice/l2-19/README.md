# L2-19 Track remaining truck capacity

Implement Load, Free and Close for a fleet of trucks. Give one goroutine exclusive ownership of state and send it requests with reply addresses.

## Local task

Tracker manages available slots through messages. Load succeeds only for a known truck with enough space. Free returns the available slots and a presence flag. Close is repeatable and subsequent queries report false.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/02-shared-state.md#l2-19)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Who can reply when loading and shutdown coincide?
2. Have several requests compete for the final slot.
3. Account for shutdown both while sending a request and while awaiting its reply.

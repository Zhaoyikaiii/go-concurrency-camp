# L1-14 Trace a select with a nil channel

Open the original exercise and cover the answer. For each iteration, record the buffer contents, the ready cases and what changes when the channel variable becomes nil.

## Local task

Implement SelectTrace as a loop around select with an initially empty channel of capacity one. Record 3 after a send. Record 2 after a receive and set the channel to nil. On default, record 1 and return the trace. Run the loop locally to check your prediction.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/01-goroutines-and-channels.md#l1-14)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Which cases can proceed in the first iteration?
2. Draw the buffer occupancy at the beginning of each iteration.
3. Trace a nil channel and a closed channel separately.

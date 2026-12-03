# L4-07 Shut down multiple producers

Have several producers write continuously to one channel. Broadcast cancellation, wait for each producer to clean up, and then close the output.

## Local task

Producers creates a shared output and starts multiple context-aware producer functions. Close the output only after every producer returns.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/04-cancellation-and-limits.md#l4-07)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Does sending a cancellation signal mean cleanup is complete?
2. Make one producer wait for a separate release signal during cleanup.
3. Let the coordinator that sees every producer return close the output.

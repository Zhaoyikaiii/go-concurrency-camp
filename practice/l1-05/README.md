# L1-05 Read from a closed channel

Send an integer zero to a buffered channel, then close it. Record the value and ok flag for two successive receives. Explain what another send would do.

## Local task

ReadTwo receives twice from the same integer channel and returns the value and ok flag for each receive.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/01-goroutines-and-channels.md#l1-05)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Does a zero prove that the channel is drained?
2. Record ok separately for the first two receives after closing the buffered channel.
3. Keep the second result of each receive.

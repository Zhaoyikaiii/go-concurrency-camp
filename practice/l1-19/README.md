# L1-19 Count messages after filtering

Start up to 100 producers, each generating an integer. Send only odd values and let the receiver determine when the stream ends.

## Local task

Odds checks each candidate concurrently and emits only odd numbers, in any order. Close the output so range terminates.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/01-goroutines-and-channels.md#l1-19)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. How can the receiver tell that the last task producing no message has finished?
2. Test an input containing only even numbers.
3. The number of workers to wait for can differ from the expected message count.

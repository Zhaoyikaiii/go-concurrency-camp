# L1-18 Collect 100 concurrently generated numbers

Have each of 100 goroutines generate a number. Let every sender finish before main collects the results. Use the smallest buffer that permits this.

## Local task

FanOut takes n and an indexed computation. Call it independently once for each index. Return a channel with capacity exactly n and close it once every task finishes.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/01-goroutines-and-channels.md#l1-18)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. How many messages can accumulate before main begins reading?
2. Assign distinct indices to the senders, pause reads and observe the completion count.
3. Count messages when calculating buffer capacity, including repeated values.

# L4-25 Batch by size or elapsed time

Send a batch as soon as it reaches size. Start the timer with its first item and flush a partial batch when time runs out.

## Local task

Batch starts a timer with the first item of each batch. Emit a nonempty batch on reaching n items, timeout, or input closure. Stop on ctx cancellation.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/04-cancellation-and-limits.md#l4-25)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Which message starts the clock for this batch?
2. After an hour of idle time, send one item and observe when its batch closes.
3. Reset the timer and give the emitted slice independent storage before building the next batch.

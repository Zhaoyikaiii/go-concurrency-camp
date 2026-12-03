# L1-03 Send 0 through 5 and finish

Have a producer send six numbers in order and a consumer receive them with range. Then try an empty input slice.

## Local task

SendAll writes the input values to out in order and closes out. The caller starts the sending goroutine.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/01-goroutines-and-channels.md#l1-03)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. How does the receiver learn that empty input has ended?
2. Try an empty slice and then a slice containing one zero.
3. Close the channel where both paths exit the send loop.

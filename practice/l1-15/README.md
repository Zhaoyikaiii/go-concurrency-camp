# L1-15 Share one output between two producers

Have two producers send ten numbers each to one channel and a third goroutine consume them. Decide who can close the shared output.

## Local task

Combine starts two producer functions that may send concurrently on the same channel. Producers only send. Close the channel after both return.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/01-goroutines-and-channels.md#l1-15)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Can either producer tell when the other has finished writing?
2. Delay the second producer's first send until the first producer is done.
3. Assign closing to the participant that can observe both producers returning.

# L1-13 Attempt a single send or receive

Write TrySend and TryReceive. Return a status immediately if the operation cannot proceed, preserving the element type's zero value as valid data.

## Local task

TrySend and TryReceive return immediately. TryReceive returns (0,false) when it receives no data value.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/01-goroutines-and-channels.md#l1-13)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. How can you distinguish an unavailable value from a received zero?
2. Fill a capacity-one channel and attempt one more write.
3. Provide an immediate return path alongside the potentially blocking operation.

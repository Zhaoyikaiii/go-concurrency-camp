# L3-23 Keep the latest N values in a ring buffer

Implement write, read and close. On overflow, a new write overwrites the oldest unread value. Allow remaining values to be read after closing.

## Local task

Ring has capacity n>=1. Write overwrites the oldest item when full. Read waits while empty and open, drains queued values after Close and returns false once drained.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/03-pipelines-and-workers.md#l3-23)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. When overwriting, how do the write position and the oldest record move?
2. With capacity one, try a read followed by a write, then two consecutive writes.
3. Closed state and the presence of buffered data are independent conditions.

# L5-10 Two workers claim the same ID

Starting with 1, several goroutines find the next empty array slot and fill it with the next sequential ID. Examine the entire operation of finding and claiming a slot.

## Local task

The zero value of Allocator assigns consecutive integer IDs starting at 1. Every call to Next must return a unique ID with no gaps.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/05-debugging-and-measurement.md#l5-10)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Do finding the next available ID and claiming it form one atomic operation?
2. Release a hundred callers together, then check their IDs.
3. Choose a single instant at which all callers can agree that a claim took effect.

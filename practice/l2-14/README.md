# L2-14 A closable FIFO queue

Implement Push, Pop and Close using sync.Cond. Pop waits on an empty queue. After closure, drain queued values before reporting the end.

## Local task

Queue supports Push, Pop and Close. Pop waits for data, drains remaining values after closure and then returns false. Push after closure returns false.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/02-shared-state.md#l2-14)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Which state changes might let a waiter proceed?
2. Close a queue with a backlog, then try an empty queue.
3. Include closure in the wait predicate and notify all affected readers.

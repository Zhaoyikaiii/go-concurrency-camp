# L4-23 Handle overload with a leaky bucket

Implement a bounded queue that drains at a fixed rate. Define its capacity and the return value for an overflowing burst.

## Local task

Leaky uses external ticks to drain the queue. Offer returns false when full. Process at most one item per tick. Close stops background work.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/04-cancellation-and-limits.md#l4-23)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Is having room in the queue the same as having a tick to drain it?
2. Submit three items before sending any ticks.
3. Test admission separately from processing rate.

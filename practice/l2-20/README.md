# L2-20 Pair dance partners from two queues

Pair leaders and followers from two waiting queues. Each person enters once and waits while no opposite role is available.

## Local task

Dance.Match(kind) waits for an opposite role before both return. kind is 0 or 1. Each call participates in one pair.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/02-shared-state.md#l2-20)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. How many admission tickets can you issue if three people of just one role have arrived?
2. Schedule only one role first, then add opposite roles one at a time.
3. Consume exactly one waiter from each side per pair.

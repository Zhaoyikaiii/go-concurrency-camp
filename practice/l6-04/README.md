# L6-04 Wait for a task group using only channels

Implement a single-use Group with the given interface for registering tasks, calling Done, and waiting. Define how the last task synchronizes with waiting callers.

## Local task

Implement a single-use CountDown with channels. NewGroup registers the initial count, Done completes one task, and every Wait caller can return once the count reaches zero.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/06-synchronization-puzzles.md#l6-04)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Could the first waiter consume the only notification that the count reached zero?
2. Start two waiters together, then have another arrive late.
3. Choose a notification that can reach all current and future waiters.

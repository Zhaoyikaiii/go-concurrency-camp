# L6-16 Santa, the reindeer, and the elves

Wake the coordinator when nine reindeer are ready or three elves form a group. When both conditions hold, apply the priority specified in the original puzzle.

## Local task

Implement a concurrency-safe coordinator. Arrive registers a deer or an elf. Next selects and removes one ready group of nine reindeer or three elves. Reindeer have priority when both are ready. Return an empty string when neither is ready.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/06-synchronization-puzzles.md#l6-16)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. If both conditions hold at the same decision point, which group goes first?
2. Accumulate six elves and nine reindeer, then schedule several groups in succession.
3. Select and deduct an entire group in one operation.

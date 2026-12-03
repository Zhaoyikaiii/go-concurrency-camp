# L6-23 Dynamic staffing ratios at a childcare center

Adults and children enter and leave independently. Always keep the number of children at or below three times the number of adults.

## Local task

Center provides adult entry and attempted exit, and child attempted entry and exit. Every change to the counts must preserve the limit of three children per adult.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/06-synchronization-puzzles.md#l6-23)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Which invariant do adult departures and child arrivals both affect?
2. Assign six children to two adults and try to let the adults leave at the same time.
3. Check and update the ratio in a single operation.

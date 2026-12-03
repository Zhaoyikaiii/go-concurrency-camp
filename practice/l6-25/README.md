# L6-25 Close a bus queue when the bus arrives

A bus carries at most 50 people. Only passengers waiting at arrival may board. Anyone arriving after boarding starts must wait for the next bus.

## Local task

Stop.Arrive registers a passenger. On arrival, Board(capacity, board) selects a batch of waiting passengers and calls board for each in order. Passengers arriving during boarding wait for the next bus.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/06-synchronization-puzzles.md#l6-25)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Which bus serves someone who joins the queue during a boarding callback?
2. Add another passenger from the first boarding callback.
3. Fix the passenger list at a well-defined arrival instant.

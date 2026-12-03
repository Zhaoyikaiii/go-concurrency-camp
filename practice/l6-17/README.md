# L6-17 Four passengers cross a river

Two kinds of passengers share a four-seat boat. Each boat can carry four of one kind or two of each. Select a captain and wait until everyone in the group has boarded before rowing.

## Local task

Boat.Board(kind,board,row) forms groups of 4+0, 0+4, or 2+2 passengers of kinds A and B. After all four board callbacks, one captain calls row. Only then may the next group board.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/06-synchronization-puzzles.md#l6-17)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Is choosing the four passengers the same as knowing all four have boarded?
2. Record departures as events too.
3. Choose the group members first, then use a rendezvous within the group to designate a single captain.

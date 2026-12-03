# L6-10 Dining philosophers

Each of five goroutines needs both its left and right forks to eat. Coordinate picking up the forks, eating, and putting them back.

## Local task

Five philosophers call Eat(i,f). Run f only while philosopher i holds forks i and (i+1)%5. Nonadjacent philosophers must be able to eat together.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/06-synchronization-puzzles.md#l6-10)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. If all five pick up the left fork first, who can get a pair?
2. Have philosophers 0 and 2 wait for each other inside their callbacks to detect needless serialization.
3. Choose an allocation rule that cannot create a cycle.

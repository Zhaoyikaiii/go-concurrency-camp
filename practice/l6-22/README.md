# L6-22 A full sushi bar waits for the whole table to leave

Fill vacancies while fewer than five people are seated. Once the table fills, wait for everyone at that table to leave before seating the next group.

## Local task

Bar.TrySeat admits one customer if possible. Once the seats fill, everyone from that table must leave before anyone new can be seated. Leave releases one occupied seat.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/06-synchronization-puzzles.md#l6-22)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Can the current count distinguish a table that was full from one that has never filled?
2. Compare a table with its first four diners to a table of five after one leaves.
3. Remember whether this table has closed to new diners.

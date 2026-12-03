# L5-23 Acquiring multiple locks in a consistent order

Several requests each update a group of players' scores. The same players can appear in different requests, and requests can list them in different orders.

## Local task

Scores.Apply increments the scores of a group of distinct players as one operation. Snapshot returns an independent slice. Concurrent callers may request the same locks in opposite orders.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/05-debugging-and-measurement.md#l5-23)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Where do two requests stall if they acquire the same locks in opposite orders?
2. Draw the wait relationship when A holds the first lock and B holds the second.
3. Choose a consistent lock order or a single transaction boundary.

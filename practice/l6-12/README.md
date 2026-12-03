# L6-12 Match pairs of ingredients

In each round the supplier puts out two different ingredients. Only the participant who lacks those two ingredients may consume them. In the extension, the supplier can keep adding to the inventory.

## Local task

Build a concurrency-safe ingredient matcher. Each Offer receives one of A, B, or C. Whenever possible, consume two different ingredients and return the participant who owns the third. Keep unmatched ingredients in stock.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/06-synchronization-puzzles.md#l6-12)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Does the inventory need flags or counts?
2. Offer two portions of the same ingredient in succession.
3. After a match, consume only the two portions actually used.

# L5-08 What gets lost in concurrent appends?

Find the race in a slice shared by several goroutines that append to it. Identify who modifies the underlying array and who modifies the slice header.

## Local task

AppendAll concurrently collects the IDs from 0 to n-1. Each ID must appear exactly once, in any order. Check slice access with -race.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/05-debugging-and-measurement.md#l5-08)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Which parts of a slice do concurrent appends modify?
2. Check the set of IDs. What could a test that only checks the length miss?
3. Give each write an exclusive slot, or protect the entire append.

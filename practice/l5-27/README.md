# L5-27 Covering interleavings in a concurrent map test

Write a repeatable stress test with contention on the same key, parallel operations on different keys, and interleaved reads and writes. Keep a tally that you can check at the end.

## Local task

Counts tallies integer keys concurrently. One caller processes each item. Return the complete tally and check it with -race and -count.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/05-debugging-and-measurement.md#l5-27)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Does your assertion check only the total number of items, or would it catch a lost update on any key?
2. Increase contention on one key while keeping some distinct keys.
3. Check concurrent writes against a deterministic final tally.

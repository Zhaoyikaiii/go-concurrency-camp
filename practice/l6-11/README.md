# L6-11 Assemble a water molecule

Two kinds of goroutines run hydrogen and oxygen callbacks. Each group of three callbacks must form exactly one water molecule.

## Local task

Water.H and Water.O each submit a callback for one atom. Each group of three consecutive outputs must contain exactly two H and one O.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/06-synchronization-puzzles.md#l6-11)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. When can you issue the first permit for the next molecule?
2. Let all the oxygen atoms arrive before adding hydrogen.
3. Enforce both the ratio within a group and the boundary between groups.

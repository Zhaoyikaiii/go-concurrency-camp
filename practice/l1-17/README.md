# L1-17 Equivalent binary trees

Write Walk to send the in-order traversal of a binary search tree. Write Same to compare the value sequences of two trees.

## Local task

Walk sends a binary tree's in-order values to out and closes it. Same compares value sequences and lets background traversals exit even after an early mismatch.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/01-goroutines-and-channels.md#l1-17)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Who might still be sending when the comparison finds a difference?
2. Compare a deep tree with a single node whose first value differs.
3. Choose a protocol to drain or cancel the traversals and apply it to both sides.

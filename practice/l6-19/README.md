# L6-19 Concurrent searches, insertions, and deletions

On a linked list, allow several searchers to coexist with a single inserter. A deleter needs exclusive access.

## Local task

ListGate.Do coordinates callbacks for search, insert, and delete. Searches may overlap a single insertion. Insertions exclude each other and a deletion excludes everyone.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/06-synchronization-puzzles.md#l6-19)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Can an ordinary reader-writer lock directly express the compatibility of searches and insertions?
2. Have a search callback release an insertion that is already in progress.
3. Make a compatibility table for every pair of roles before designing the synchronization protocol.

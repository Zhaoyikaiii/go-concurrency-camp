# L6-06 Readers and writers share a room

Design a protocol that allows several readers to read together and gives writers exclusive access. Then try to give a queued writer a turn even when readers keep arriving.

## Local task

Implement Room.Read and Room.Write to run callbacks. Readers may run concurrently and writers require exclusive access. In your solution notes, discuss fairness under a steady stream of readers.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/06-synchronization-puzzles.md#l6-06)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Can a single exclusive lock let readers run concurrently?
2. Have a second reader release the first reader from inside its callback.
3. Match the duration of the permission to the interval in which the actual read or write occurs.

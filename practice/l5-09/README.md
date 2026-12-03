# L5-09 A map that locks only writes

Review Get, Put, and Len in a custom Map. Write a test in which readers repeatedly call Len while a writer keeps calling Put.

## Local task

The zero value of Registry must be ready for use. Put and Len must support concurrent calls, and Len must count distinct keys. Run the standard tests and the race detector.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/05-debugging-and-measurement.md#l5-09)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Who updates the map state that the built-in len reads?
2. Have other goroutines repeatedly read the length while a write is in progress.
3. Use a consistent synchronization scheme for every access to the map.

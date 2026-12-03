# L2-01 Concurrent counter

Provide Inc and Value on a counter protected by a mutex and allow many goroutines to access it concurrently.

## Local task

The zero value of Counter is ready to use. Inc increments by one. Value can be called during a write.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/02-shared-state.md#l2-01)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Do all access paths protect the same counter?
2. Run with -race and compare the access paths in Inc and Value.
3. Use the same locking convention for reads and writes.

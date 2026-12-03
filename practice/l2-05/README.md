# L2-05 A read-mostly cache

Implement concurrent Get and Set for a key-value cache and define what the read and write locks protect.

## Local task

Cache is ready to use at its zero value. Set replaces a string. Get returns its value and a presence flag. Use shared read locking for large numbers of readers.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/02-shared-state.md#l2-05)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Do readers modify shared data?
2. Access existing and new keys in parallel and run the race detector.
3. Include initial map creation in the synchronized write operation.

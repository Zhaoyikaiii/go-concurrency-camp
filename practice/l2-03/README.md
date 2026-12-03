# L2-03 Maintain a monotonic maximum

Implement UpdateMax. Multiple writers submit candidates to one object and readers can retrieve the current maximum at any time.

## Local task

Implement Max with initial value 0. Update accepts only larger values. Load can read at any time.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/02-shared-state.md#l2-03)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Will the old value you read necessarily still be current when you write?
2. Let many small values compete with a large one.
3. If using CAS, consider which value to start from after a comparison fails.

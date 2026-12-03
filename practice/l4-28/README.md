# L4-28 Bound concurrency and collect every error

Use maxParallel to cap the number of functions running at once. Keep every failure and return an aggregate error after all submitted work finishes.

## Local task

LimitedErrors runs at most n functions at a time. Continue after individual failures. Every error must be discoverable with errors.Is.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/04-cancellation-and-limits.md#l4-28)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Does the concurrency limit determine which errors propagate?
2. Make both the third and the first task fail.
3. Keep a path to completion for every task accepted.

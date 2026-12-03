# L3-13 Collect every task failure

Run a group of potentially failing downloads concurrently. First wait for all and return any one error, then implement collection of every error.

## Local task

AllErrors runs every function concurrently, waits for completion and combines every failure into an error that supports errors.Is.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/03-pipelines-and-workers.md#l3-13)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Who will collect later errors once the first error occurs?
2. Give the last task to finish a unique sentinel error.
3. Distinguish waiting for all tasks from cancelling them all.

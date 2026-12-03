# L2-17 Check whether a task group is empty

Add TryWait to a custom wait group. Report whether all tasks have finished now while retaining a blocking Wait.

## Local task

Implement Group with a usable zero value. Add registers the count before a new round. Done subtracts one. TryWait immediately reports whether the count is zero and Wait blocks until it is.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/02-shared-state.md#l2-17)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Does checking the current state require waiting?
2. Register two tasks and finish just one before observing both interfaces.
3. Use one protected count to drive both the query and the wakeup.

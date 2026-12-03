# L4-14 Cancel a task group on its first error

Run context-aware functions concurrently. Notify the group when a function fails, and wait for all tasks to exit before returning the first error.

## Local task

FirstError starts context-aware tasks concurrently. The first error triggers cancellation. Wait for the remaining tasks to finish before returning.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/04-cancellation-and-limits.md#l4-14)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Should the error come from the failing task or one cancelled afterward?
2. Have the first failing task wait until its peers are ready.
3. Track the error, broadcast cancellation, and wait for completion as distinct steps.

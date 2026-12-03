# L4-15 Add a timeout to a WaitGroup wait

Wrap Wait to distinguish completion from timeout. Explain what happens to registered tasks after the wait times out.

## Local task

WaitFor returns true when the group finishes and false when the wait times out. The tasks continue and eventually release the helper waiter.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/04-cancellation-and-limits.md#l4-15)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Does a timeout complete the tasks on the caller's behalf?
2. Let the wait time out, then call Done explicitly.
3. Signal completion in a way that still works after the caller leaves.

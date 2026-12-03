# L7-18 Drain a task processor before a deadline

Allow Submit and Shutdown to run concurrently. On shutdown, stop accepting work, drain admitted tasks, and cancel handlers still running when the deadline expires.

## Local task

Processor executes admitted tasks in the background. Submit reports admission. Shutdown immediately closes admission and waits for accepted tasks to drain. If its context finishes first, cancel the tasks' runtime context and return the corresponding error.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/07-projects-and-labs.md#l7-18)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Describe stopping admission, waiting for accepted tasks, and requesting termination as three separate actions.
2. Atomically close admission before watching the active count fall to zero.
3. Have tasks use a context owned by the processor and cancel it when the drain deadline expires.

# L7-19 Handle the first and second interrupt

Handle SIGINT in a program with a background process. The first interrupt asks it to stop gracefully. A second interrupt forces immediate termination if it is still running.

## Local task

Interrupts listens to injected signals. On the first interrupt, call startDrain, which should return immediately. Then wait for drained or another interrupt. A normal drain returns false. On the second interrupt call force and return true.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/07-projects-and-labs.md#l7-19)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Distinguish the states before and after the first signal.
2. Keep reading signals after starting the drain.
3. Use two callbacks to record what happened so tests can observe a forced exit.

# L6-03 Run a function once using only channels

Implement Do(f) for concurrent callers, with channels as the only synchronization primitive. Consider what a new caller sees while f is still running.

## Local task

Implement NewOnce and Do using only channels. By the time any Do call returns, the callback chosen to run must have finished.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/06-synchronization-puzzles.md#l6-03)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Can the same signal both grant the right to run and announce completion?
2. Pause inside the callback, then start a second caller.
3. Use one piece of state to choose the caller that runs f and another to announce completion.

# L3-26 Generate squares up to a threshold

Implement a squares generator and a predicate-based TakeUntil. Connect logging, consumption and the stop signal into one pipeline.

## Local task

Squares returns the sequence of positive squares starting at 1 and no greater than limit. A downstream reader that stops early can cancel via context.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/03-pipelines-and-workers.md#l3-26)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Do you keep or discard a square exactly at the threshold?
2. Compare limits of 8 and 9.
3. Propagate the stop signal all the way to the upstream square generator.

# L3-27 Map in parallel and reduce

Distribute input among N workers to apply a map operation. Use the supplied reduction function to accumulate a single result from an initial value.

## Local task

MapReduce runs mapper with n>=1 workers, then adds every result to the initial integer.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/03-pipelines-and-workers.md#l3-27)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Should each worker add the initial value, or should it be added only once overall?
2. Give empty input a nonzero initial value.
3. Give local computation and global reduction separate ownership of their data.

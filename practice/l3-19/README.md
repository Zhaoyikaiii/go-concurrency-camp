# L3-19 Merge two sorted streams

Merge two ascending channels into one ascending stream. When one input ends, emit the tail of the other.

## Local task

MergeSorted merges two ascending inputs as streams, keeping duplicates and continuing with the other input after one is exhausted.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/03-pipelines-and-workers.md#l3-19)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. How many candidate values must you keep from each input?
2. Make both leading values 4 and close one input early.
3. After taking the smaller value, advance only its input.

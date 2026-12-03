# L3-14 A stream of values and errors

Have a generation stage produce values or item-level errors. Downstream, sum the values and count failed items separately.

## Local task

Reduce consumes a stream of Result values. Count items with a non-nil Err as failures. Add Value from every other item. Report the sum and the failure count.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/03-pipelines-and-workers.md#l3-14)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Does the error belong to the entire pipeline or to one record?
2. Place an error between the first and last successful values.
3. Keep consuming until the input ends.

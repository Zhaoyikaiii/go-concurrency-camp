# L3-07 An integer pipeline

Connect generation, transformation and reduction stages. Start with a sum of squares, then introduce filtering before mapping.

## Local task

SquareSum builds a pipeline that filters, squares and sums. evenOnly selects whether to retain only even inputs.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/03-pipelines-and-workers.md#l3-07)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Which stage closes its output first on empty input?
2. Set the filter to reject every element.
3. Identify each stage's input, output and responsibility for closing.

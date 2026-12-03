# L3-08 Chain n transformation stages

Implement inc so each stage reads an input stream and adds one to every value. The caller chooses the number of stages.

## Local task

Chain passes one input through n asynchronous increment stages. With n=0 it is the original stream. The final output closes.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/03-pipelines-and-workers.md#l3-08)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Which channel should the next stage read?
2. Try zero, one and two stages and observe the first value at each stage.
3. Use the output of each new stage as the next stage's input.

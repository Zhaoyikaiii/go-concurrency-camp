# L3-10 Fan out to consumers of different speeds

Distribute one stream among several outputs. Try round-robin distribution and distribution to whichever consumer is ready.

## Local task

Dispatch sends values to two receivers. With roundRobin true, alternate starting on the left. Otherwise, send to either ready receiver. The caller owns the output channels.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/03-pipelines-and-workers.md#l3-10)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Which send cases can each distribution policy enable?
2. Set one output to nil and leave buffer space on the other.
3. Track the state required by each distribution policy.

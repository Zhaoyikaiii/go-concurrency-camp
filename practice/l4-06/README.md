# L4-06 Take n items from an infinite stream

Implement repeatFn and take. The former calls a function on demand and the latter delivers at most n items. The caller stops any remaining work.

## Local task

Repeat calls fn repeatedly to produce values. Take delivers at most n values. The caller explicitly cancels upstream after collecting enough.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/04-cancellation-and-limits.md#l4-06)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Who knows the producer is still working after three items arrive?
2. Take zero items from an input that never produces a value.
3. Identify when downstream consumption ends and when upstream generation stops.

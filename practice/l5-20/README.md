# L5-20 How long does a message take to cross N stages?

GoPL 9.4 asks you to build a goroutine pipeline of arbitrary length. Measure the time and resources needed to pass one value through every stage.

## Local task

Stages passes value through n forwarding stages, each adding one. All stages from this invocation must be able to exit by the time it returns. Benchmark different chain lengths.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/05-debugging-and-measurement.md#l5-20)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

After the regular tests pass, run `go test -run '^$' -bench . -benchmem` here. Record the time and allocation count for each size.

## Hints

1. Does the measurement include pipeline setup, per-hop communication, or both?
2. Compare zero, one, and 256 stages.
3. Record exactly which operations each benchmark measures before interpreting the timings.

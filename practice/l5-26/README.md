# L5-26 Reconstructing a stall from an execution trace

Adapted from the Go execution tracing example. Trace a small worker pool and use a channel to pause and resume one task.

## Local task

Trace records work as a Go binary execution trace, writes it to w, and stops tracing before returning. Open the result with go tool trace.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/05-debugging-and-measurement.md#l5-26)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

After the tests pass, run `go test -count=1 -run TestTraceFile -args -camp.trace=trace.out` to save the trace from this run. Inspect the goroutine execution order with `go tool trace trace.out`.

## Hints

1. How many execution traces can be active at once?
2. Trace just one controlled block and wake-up.
3. Make sure tracing stops before the caller reads the complete output.

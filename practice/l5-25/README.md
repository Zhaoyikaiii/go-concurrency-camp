# L5-25 Finding a slow consumer with a block profile

Adapted from the official diagnostics documentation. Have several producers send messages to a slow consumer. Collect a block profile and find the call site with the most cumulative wait time.

## Local task

Capture enables block profiling, runs work, writes a human-readable block profile (debug=1) to w, then disables sampling before returning. This exercise runs in its own process.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/05-debugging-and-measurement.md#l5-25)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. During which part of the run does sampling need to be active?
2. Generate a sample using a channel operation that must wait for its peer.
3. Use runtime/pprof to export the block profile and restore the sampling setting afterward.

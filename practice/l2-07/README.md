# L2-07 Meter concurrent I/O

Wrap io.Reader and io.Writer to count bytes transferred and calls made for reads and writes separately. Implement the read statistics interface from the Go exercise.

## Local task

NewMeter wraps an io.Writer. Write forwards the underlying n and err. Stats returns a consistent pair of bytes written and calls made. Reader metering is the corresponding extension from the original exercise.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/02-shared-state.md#l2-07)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Should a short write count requested or transferred bytes?
2. Have the underlying writer accept only two bytes at a time.
3. Commit both statistics from each call together.

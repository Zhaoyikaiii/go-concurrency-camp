# L4-17 Make a Reader cancellation-aware

Check a context before starting the next io.Reader.Read. Preserve the byte count and error from the underlying reader.

## Local task

Reader wraps an io.Reader. If ctx is cancelled before Read, return (0, ctx.Err()) immediately. Otherwise return the underlying result.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/04-cancellation-and-limits.md#l4-17)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Did cancellation happen before the read or after it began?
2. Read one byte, cancel, and check how many bytes remain in the underlying reader.
3. Check the context at the boundary where the underlying Read begins.

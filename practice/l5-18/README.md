# L5-18 Sharing a sync.Pool across buffer sizes

Examine what happens when occasional large requests and frequent small ones reuse bytes.Buffer values. Define a separate policy for returning large buffers.

## Local task

Implement BufferPool. Put rejects buffers with capacity greater than max and reports whether it accepted the buffer. Get always returns a usable buffer of length zero.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/05-debugging-and-measurement.md#l5-18)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. What is retained for reuse: the length or the underlying capacity?
2. Alternate returning very large and very small buffers to the same pool.
3. Test the admission policy separately from resetting a buffer for reuse.

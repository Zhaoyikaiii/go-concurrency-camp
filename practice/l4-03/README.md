# L4-03 Cancel a blocked generator

Return a stream from a generator and let the caller cancel after receiving enough values. Make both the generator and the squaring stage respect the context.

## Local task

Generate and Square form a cancellable two-stage pipeline. Each owns and closes its output and must exit even if the reader stops consuming.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/04-cancellation-and-limits.md#l4-03)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Can a sender blocked mid-send reach a cancellation check at the top of its loop?
2. Start both stages with no downstream reader.
3. Listen to Done where the operation can actually block.

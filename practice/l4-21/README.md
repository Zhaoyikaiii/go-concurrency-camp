# L4-21 Build a token bucket with burst capacity

Implement Wait on a bucket that starts full and refills at fixed intervals until it reaches capacity.

## Local task

Bucket starts with burst tokens and adds one per interval up to burst. Wait supports cancellation. Close releases background resources.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/04-cancellation-and-limits.md#l4-21)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. How many tokens can accumulate while the bucket is idle?
2. Use every initial token, then cancel a waiter before the next refill.
3. Identify the capacity, refill interval, and lifetime of each waiter.

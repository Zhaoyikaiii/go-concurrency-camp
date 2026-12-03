# L4-20 Limit crawler start frequency

Following loong's exercise, start at most one fetch per second. Earlier slow requests may still be running.

## Local task

Pace starts at most one fetch per interval. The first can start immediately. Slow fetches must not delay the next start. Wait for all work to finish before returning.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/04-cancellation-and-limits.md#l4-20)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Are you limiting start frequency or the number running at once?
2. Make each fetch last two start intervals.
3. Separate start pacing from the final wait for completion.

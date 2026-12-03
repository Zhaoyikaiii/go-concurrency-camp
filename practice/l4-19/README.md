# L4-19 Allocate permits by task weight

Let small and large tasks request different numbers of permits at once. Implement grouped acquisition and release.

## Local task

Weighted.Acquire(n) acquires the full weight at once. Release(n) may return part of the permits held. Every request fits within total capacity.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/04-cancellation-and-limits.md#l4-19)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. What happens if a task holds part of a request while waiting for the rest?
2. Set capacity to 5, use 3, and request another 3.
3. Deduct the entire weight in one protected state change.

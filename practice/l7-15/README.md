# L7-15 Compute a key once for overlapping calls

Let simultaneous queries for the same key share one computation's value or error. Then try the cancellable memoization variant in GoPL 9.3 and decide which results may stay in the cache.

## Local task

Make the zero value of Group usable. Do lets overlapping requests for one key share a computation and its result. Different keys can compute concurrently. Remove the record when done so that the next call runs again, including after an error.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/07-projects-and-labs.md#l7-15)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Track whether a call for the key is already running.
2. Waiters need to see the same completed result. Avoid holding a lock long enough to block computations for other keys.
3. Consider the order of removing the record and waking the waiters after completion.

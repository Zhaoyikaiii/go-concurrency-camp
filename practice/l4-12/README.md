# L4-12 Race mirror requests

Contact several mirrors concurrently, take the first result, and cancel the other requests. Also race two sites under a shared timeout.

## Local task

Fastest starts every mirror query, returns the first value to finish, and cancels the other context-aware calls. An empty list or cancelled parent context returns an error.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/04-cancellation-and-limits.md#l4-12)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. What work can the remaining requests abandon once a result arrives?
2. Have the fast site wait until the slow site has started.
3. Derive one cancellation signal for this group of mirror queries.

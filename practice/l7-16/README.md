# L7-16 Batch requests for different keys over a short window

Build a request batcher that sends keys arriving during a short window to a batch backend and returns each key's result to its original callers.

## Local task

Batcher starts a window of length window on the first request. Deduplicate keys within each window, call the backend once, and send each result to all waiters for its key. Get waits synchronously. Stop ends service after the current window has completed.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/07-projects-and-labs.md#l7-16)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Keep the keys of this batch together with all waiters for each key.
2. Measure one window from the first request so that a lone request also triggers a batch.
3. After handing off a batch, create a new map for the next one. Broadcast backend results by key.

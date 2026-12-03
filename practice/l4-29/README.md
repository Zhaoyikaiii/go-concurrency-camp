# L4-29 Retry tasks within individual limits

Run tasks concurrently with a retry limit for each one and record each final error. Respond to context cancellation during waits and before resubmission.

## Local task

RetryAll returns final errors in task order. Retries counts the extra attempts allowed after the first failure. Keep at most n tasks in flight and stop starting attempts on cancellation.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/04-cancellation-and-limits.md#l4-29)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Does the initial call use up one retry?
2. Cancel the context just before a failing attempt returns.
3. Check the remaining attempts and the cancellation state before starting another try.

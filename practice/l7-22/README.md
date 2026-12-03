# L7-22 Borrow and return connections concurrently

Manage reusable connections up to a limit. Support waiting to borrow, returning a connection, and closing the pool. Simulate connections with an injected factory to avoid requiring a database.

## Local task

Pool manages connections represented by integer IDs, up to a fixed positive limit. When exhausted, Borrow waits for a return or context cancellation. Release returns a connection. Close wakes waiters and rejects subsequent borrows.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/07-projects-and-labs.md#l7-22)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Draw the sequence for borrowing, waiting, and returning when capacity is one.
2. While waiting, watch for an available resource, pool closure, and caller cancellation.
3. A borrower may return a connection after closure. Define cleanup for this case.

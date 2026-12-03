# L4-18 Limit tasks in flight

Use a cancellable semaphore to cap concurrent downstream calls at K. Every task that acquires a permit returns it on completion.

## Local task

Semaphore acquires a single slot atomically. If cancelled while waiting, return ctx.Err(). Release returns a held permit.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/04-cancellation-and-limits.md#l4-18)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Has a cancelled waiter ever owned a slot?
2. Fill two slots and cancel a third waiter.
3. Pair each successful acquisition with a release and handle cancelled waits separately.

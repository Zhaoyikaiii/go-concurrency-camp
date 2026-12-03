# L5-16 Testing a deadline with virtual time

Test a context deadline inside testing/synctest.Test. Call Wait to let asynchronous work triggered by the clock settle.

## Local task

After derives a context with a deadline from parent and returns its cancel function. It stays active until d has elapsed and then reports DeadlineExceeded. If the parent or the caller cancels earlier, it reports Canceled. The tests use virtual time.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/05-debugging-and-measurement.md#l5-16)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. After the virtual clock advances, what still needs to happen before asynchronous work has finished?
2. Compare one nanosecond before the deadline with the exact deadline.
3. Trigger early cancellation and natural expiry separately and check Err in each case.

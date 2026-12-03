# L5-07 A WaitGroup and a full results channel

Workers send to an unbuffered or small results channel. The main goroutine calls Wait before receiving. Trace the dependencies that cause some capacities to deadlock.

## Local task

In CollectWorkers, each worker sends its ID to a results channel of the specified capacity. Return all the results, including when capacity is zero.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/05-debugging-and-measurement.md#l5-07)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Who receives results while the main goroutine waits for the workers?
2. Try capacities of 0, 1, and 2 in turn.
3. Let collection overlap with sending. Close the channel once the last sender finishes.

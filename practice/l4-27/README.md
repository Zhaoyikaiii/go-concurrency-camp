# L4-27 Collect the first 100 odd numbers

Use a fixed number of workers to generate candidates continuously. When the main goroutine has received 100 odd numbers, tell all workers to stop.

## Local task

FirstOdds starts the specified number of workers that repeatedly call next. Return the first count odd numbers received and stop all workers. Concurrent calls to next are allowed.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/04-cancellation-and-limits.md#l4-27)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Can a worker about to send see the stop signal once the quota is full?
2. Try a quota of zero, then a quota of one hundred.
3. Give blocked senders a way to exit before waiting for them to finish.

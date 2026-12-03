# L1-01 Wait for two counters to finish

Start two goroutines. Have one count from 0 to 100 and the other from 100 to 0. Label each one's output and have main wait until both finish.

## Local task

CountBoth(n, emit) starts up and down counters concurrently. Each calls emit from 0 to n or from n to 0, respectively. Return when both finish. Assume n is nonnegative.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/01-goroutines-and-channels.md#l1-01)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Who waits for both counters?
2. Have the first up callback wait for the first down callback. Where would a sequential implementation stop?
3. Register both tasks before starting them and wait for them before returning.

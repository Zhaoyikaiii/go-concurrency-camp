# L5-21 Measuring throughput on two unbuffered channels

In GoPL 9.5, two endpoints exchange ping and pong repeatedly over two unbuffered channels. Write a repeatable benchmark.

## Local task

Ping performs n round trips over two unbuffered channels and calls ack once after each complete round trip. Both endpoints must stop when it returns.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/05-debugging-and-measurement.md#l5-21)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

After the regular tests pass, run `go test -run '^$' -bench . -benchmem` here. Record the time and allocation count for each size.

## Hints

1. Are you counting messages or round trips?
2. Set n to 1 and identify the two handoffs.
3. Count a round trip once the second handoff has completed.

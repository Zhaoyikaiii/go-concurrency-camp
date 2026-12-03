# L5-22 Measuring the gains from parallel matrix multiplication

Compare sequential matrix multiplication with a row-parallel version, then use a WaitGroup to track when each row is complete.

## Local task

Multiply computes the product of valid matrices A (m × k) and B (k × n) concurrently. You may assign one worker to each result row.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/05-debugging-and-measurement.md#l5-22)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

After the regular tests pass, run `go test -run '^$' -bench . -benchmem` here. Record the time and allocation count for each size.

## Hints

1. How many writers does each result cell have?
2. Use rectangular matrices to check your index order.
3. Let workers write independent rows, then wait for them all before returning.

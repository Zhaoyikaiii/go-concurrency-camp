# L5-19 Partitioning CPU-bound work

GoPL 8.5 splits a Mandelbrot image into rows or regions for workers. Exercise 9.6 also varies GOMAXPROCS.

## Local task

Rows distributes pixel calculations among workers and returns results from left to right, top to bottom. Use the local benchmark to compare worker counts on a fixed workload.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/05-debugging-and-measurement.md#l5-19)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

After the regular tests pass, run `go test -run '^$' -bench . -benchmem` here. Record the time and allocation count for each size.

## Hints

1. Should the output layout change when you change how work is divided?
2. Start with three columns and two rows and check the row indices by hand.
3. Hold the input and the total work constant when measuring different levels of parallelism.

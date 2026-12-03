# L3-16 Four roles print FizzBuzz

Assign one goroutine each to ordinary integers, multiples of 3, multiples of 5 and multiples of both. Produce one ordered sequence together.

## Local task

FizzBuzz assigns the appropriate integers to four roles and calls emit to produce the strings in order.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/03-pipelines-and-workers.md#l3-16)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Who handles an integer divisible by both numbers?
2. Trace 14 through 16 and note which role gets permission each time.
3. Give each integer to exactly one role and wait for its output before advancing.

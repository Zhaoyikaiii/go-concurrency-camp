# L2-21 Print zero, odd and even numbers in turn

Assign zero, odd and even numbers to three goroutines that produce output only through their respective callbacks. Print a zero before every positive integer.

## Local task

ZeroOddEven coordinates three roles. Each calls emit(role,value) for its own values, with role equal to zero, odd or even.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/02-shared-state.md#l2-21)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Which role gets to print after a zero?
2. Draw the final round for an odd and an even upper bound.
3. Let one token represent permission to run the next callback.

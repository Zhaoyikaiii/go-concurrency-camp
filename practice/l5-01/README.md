# L5-01 Which iteration owns the loop variable?

Predict what the goroutines in the linked Chinese exercise will read from the loop variable, then make main wait explicitly for them. Compare declaring the variable with := in the loop and assigning to a variable declared outside it.

## Local task

Capture starts n goroutines in a loop. Each records its own iteration index. In the language-version experiment, compare declaring a variable inside the loop with reusing one declared outside.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/05-debugging-and-measurement.md#l5-01)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Does the closure capture a new variable on each iteration or the same variable declared outside the loop?
2. Make every goroutine wait for the same signal. Release them together after the loop so they can read their indices.
3. Pass the value for the relevant iteration explicitly to each goroutine.

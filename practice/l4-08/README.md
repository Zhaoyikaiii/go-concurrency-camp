# L4-08 Time out a function call

Wrap a function that takes no context in a call with a timeout. Explain how the underlying work ends if the caller returns first.

## Local task

WithTimeout wraps a function that takes no context. Return context.DeadlineExceeded on timeout. If the function later finishes, handing off its result must not leak a goroutine.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/04-cancellation-and-limits.md#l4-08)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Who receives the result if the caller has left?
2. Let the wrapped function finish only after the caller returns.
3. Give a late result a way out that does not require the caller to keep receiving.

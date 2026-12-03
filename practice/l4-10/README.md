# L4-10 Carry a request ID through a call chain

Use context to carry a request ID downstream and define the default when an ID is missing.

## Local task

WithID derives a request context. ID reads the identifier and returns an empty string when it is absent. Use a distinct key type to avoid collisions.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/04-cancellation-and-limits.md#l4-10)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Could two requests read the same global string?
2. Derive two child contexts simultaneously, then query the parent.
3. Consider the scope of the key separately from the scope of the request.

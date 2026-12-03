# L1-09 Run three callbacks in order

Call first, second and third from separate goroutines. Coordinate them so their callbacks run in that order regardless of startup order.

## Local task

NewOrder returns a coordinator with three methods that may be called concurrently. Each runs its callback after the preceding callback finishes. Each role is called once per round.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/01-goroutines-and-channels.md#l1-09)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Which event marks completion of the preceding callback?
2. Start the third method first and check that it cannot log anything yet.
3. Pass a completion notification between each pair of adjacent steps.

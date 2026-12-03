# L6-13 Call the cook once for an empty pot

Several diners each take a serving from a common pot. When the pot is empty, ask the cook once to replenish it with M servings.

## Local task

Pot starts empty. Each refill replenishes it with M servings. Take consumes one serving. When several diners find the pot empty together, only one may call refill.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/06-synchronization-puzzles.md#l6-13)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Who turns the observation “the pot is empty” into a single refill request?
2. Have 17 diners share a pot with capacity four.
3. Distinguish a refill in progress from servings ready to take.

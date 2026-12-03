# L1-11 Alternate Foo and Bar

Give two goroutines distinct print callbacks, each called n times. Try the Chinese variant that prints two digits and two letters per round.

## Local task

Alternate starts two printing roles and calls foo and bar in strict alternation, n times each.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/01-goroutines-and-channels.md#l1-11)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Who gets the first turn?
2. Run one round. Does the final handoff still have a receiver?
3. Consider separate completion conditions for a regular round and the last round.

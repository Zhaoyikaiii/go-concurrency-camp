# L1-12 Read the first ready input

Use select to wait for a value on either of two channels and return the value received.

## Local task

First receives one ready value from two inputs. One input may be nil. At least one will deliver a value.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/01-goroutines-and-channels.md#l1-12)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. What does a nil input do to its select case?
2. Make each side the only ready input in turn.
3. Put both receives in the same select.

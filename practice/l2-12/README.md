# L2-12 Wait until a withdrawal is possible

A depositor adds 10 at a time and a withdrawing goroutine needs 50. Wait while funds are insufficient and recheck after waking.

## Local task

Wallet starts at 0. Deposit adds a positive amount. Take waits for sufficient funds and deducts the requested amount in one operation.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/02-shared-state.md#l2-12)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Does waking guarantee a sufficient balance?
2. Deposit 40 and then 10, observing when the withdrawal completes.
3. Check the condition and deduct the balance under the same protection.

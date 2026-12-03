# L2-08 Open, transact on and close a bank account

Share an account among several callers. Treat checking the balance and deducting a withdrawal as one operation and handle concurrent closure.

## Local task

NewAccount opens an account with a nonnegative balance. Withdraw rejects overdrafts, negative amounts and operations after closure. Close succeeds once. Balance can read the final balance.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/02-shared-state.md#l2-08)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Can a second withdrawal interleave between the balance check and the deduction?
2. Let two withdrawals of 80 compete for a balance of 100.
3. Treat the balance and the account's open status as one unit.

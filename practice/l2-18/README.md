# L2-18 Give one goroutine ownership of an account

The bank in GoPL 9.1 keeps its balance in a dedicated goroutine. Extend Withdraw so concurrent callers each receive their own success or failure result.

## Local task

OwnerAccount manages the balance in a dedicated goroutine. Withdraw gets the result through a per-request reply. Close waits for the owner to exit. Withdraw returns false thereafter.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/02-shared-state.md#l2-18)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. How would a shared reply channel route each answer to the right request?
2. Interleave affordable and unaffordable withdrawals.
3. Include the reply address in the request to the owner.

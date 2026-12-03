# L2-09 Transfer between accounts

Implement Transfer so that both account changes stay consistent. Run transfers from A to B and B to A concurrently.

## Local task

NewBank copies the initial balances. Transfer moves money between distinct valid indices, rejecting negative amounts or insufficient funds. Balances returns a snapshot.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/02-shared-state.md#l2-09)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Is this two independent operations or one transaction affecting two locations?
2. Compare the lock order for A to B and B to A.
3. Start with a minimal critical section that preserves the total before considering finer-grained locking.

# L4-26 Share a processing budget across a user's requests

First limit a free operation to ten seconds. Then give each free user ten seconds shared across requests, charging the sum of actual processing times. Handle paid users separately.

## Local task

Implement the concurrent budget ledger first. Reserve atomically grants the available duration for a user and grants paid users the full request. Refund returns unused time.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/04-cancellation-and-limits.md#l4-26)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Can two requests see the same remaining balance?
2. Make four requests reserve six seconds each and check the total granted.
3. Distinguish time reserved, consumed, and refunded.

# L4-13 Take the fastest replica in each search category

Split a search into categories with interchangeable replicas. Race the replicas within each category and collect results across categories.

## Local task

Search takes the fastest value from each nonempty group of replicas and returns results in category order. Return the parent context error on cancellation.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/04-cancellation-and-limits.md#l4-13)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Can cancelling the losing replicas in one category affect the next category?
2. Make two categories finish in the opposite order from their input order.
3. Distinguish the lifetime of a race within a category from that of the overall collection.

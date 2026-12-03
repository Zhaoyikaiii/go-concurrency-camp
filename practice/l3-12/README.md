# L3-12 Compute in parallel batches

Divide the input into fixed-size batches. Process a batch in parallel and wait for it to finish before starting the next.

## Local task

Batches processes at most n items per batch in parallel. Finish the whole batch before starting another and deliver results in input order.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/03-pipelines-and-workers.md#l3-12)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. If an initial task slows down, when can the next batch start?
2. Use five jobs and a batch size of two to inspect the final batch.
3. Give each batch its own completion boundary.

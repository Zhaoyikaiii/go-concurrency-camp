# L3-02 Collect results by input position

Call fetch concurrently for each ID and return results in their original positions, including repeated IDs.

## Local task

FetchAll calls fetch for every input position, preserving order and duplicates. Every request has finished when the function returns.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/03-pipelines-and-workers.md#l3-02)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Does a result belong to an ID or an input position?
2. Try A, B, A and deliberately finish B first.
3. Keep the submission index with each job.

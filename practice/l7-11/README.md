# L7-11 Count lines across a set of documents

Replace the textbook's sequential reads with concurrent reads. Sum the newline counts across responses and handle failures.

## Local task

TotalLines uses open to obtain document streams and counts logical lines. An empty document contributes zero. Count a final line even without a terminating newline. Close each stream you successfully opened, and return open or read errors to the caller.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/07-projects-and-labs.md#l7-11)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. List examples for an empty document, a trailing newline, and no trailing newline.
2. Keep cleanup within the scope of processing a single document.
3. Ensure the collector can receive both line counts and read errors.

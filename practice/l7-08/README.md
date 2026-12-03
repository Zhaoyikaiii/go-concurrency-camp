# L7-08 A file digest tree with bounded concurrency

Split traversal, hashing, and result collection into a pipeline. Limit the number of active hashers and allow the whole pipeline to shut down on error.

## Local task

Digests processes paths with at most limit concurrent reads, where limit is positive. On success it returns each path's MD5. On a read error or cancellation, return an error and wait for work already started to stop. The tests supply the reader.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/07-projects-and-labs.md#l7-08)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Calculate one file's digest first and determine the empty-input result.
2. Acquire a concurrency slot before reading. Measure the bound by counting blocked reads.
3. On an error, still wait for every worker you started to stop.

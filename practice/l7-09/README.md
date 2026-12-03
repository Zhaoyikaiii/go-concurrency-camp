# L7-09 A stable fingerprint for a directory

Hash the files in parallel, then combine their digests in a deterministic file order to obtain a single directory digest.

## Local task

Fingerprint retrieves file contents concurrently. In lexicographic path order, concatenate each file's raw 16-byte MD5 digest, then hash the concatenation once with MD5. Empty input yields MD5(nil).

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/07-projects-and-labs.md#l7-09)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Write down the sequential aggregation order first.
2. Read completion order may differ from path order. Retain the path or position for each result.
3. The final hash takes binary digests. Check that you are not feeding it hexadecimal text.

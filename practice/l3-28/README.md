# L3-28 Read the first m lines across sorted files

Each io.Reader provides sorted lines. Read concurrently to obtain the first m lines in global lexicographic order.

## Local task

SortedHead takes the globally smallest m lines from individually sorted text readers, preserving duplicates. For m=0 it can return immediately. Report read errors.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/03-pipelines-and-workers.md#l3-28)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. What must you know about each input to identify the next globally smallest line?
2. Give one input an empty file and two others the same first line.
3. Once you have enough lines, specify how the reading goroutines finish.

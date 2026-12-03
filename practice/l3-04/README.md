# L3-04 Read files and search text in parallel

First implement cat for multiple files. Add keyword search over a file list, one directory and a recursive directory tree. Use temporary directories for input.

## Local task

Grep recursively searches file contents under an fs.FS and returns matching relative paths in any order. Propagate read errors. Use a virtual directory to test concurrent traversal.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/03-pipelines-and-workers.md#l3-04)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Who must still be running when work for a subdirectory is added?
2. Put the same word in two different directories.
3. Mark the lifetimes of traversal, file reading and result aggregation separately.

# L3-05 Find filenames and return paths in stable order

Traverse directories in parallel, match filenames and sort the output after every subdirectory finishes.

## Local task

FindName recursively searches an fs.FS for regular files whose names contain fragment. Return the paths in sorted order.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/03-pipelines-and-workers.md#l3-05)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Which participates in matching, the filename or the contents?
2. Reverse the order in which you create the two directories.
3. Determine the public result order after collecting every match.

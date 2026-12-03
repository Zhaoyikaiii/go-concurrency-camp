# L3-06 Count letter frequencies in parallel

Split several texts among goroutines and combine their frequency counts. Follow the Go exercise's treatment of Unicode, case and nonletters.

## Local task

Frequency counts Unicode letters after converting them to lowercase and ignores punctuation and digits. Count each input text independently, then merge.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/03-pipelines-and-workers.md#l3-06)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Who modifies each local counter and the final counter?
2. Put the same letter in two strings and mix in punctuation.
3. Keep writes local to each goroutine where possible, then aggregate.

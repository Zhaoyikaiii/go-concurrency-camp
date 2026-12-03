# L5-14 Replacing a configuration snapshot atomically

Publish a configuration with interdependent fields. Each read must return one complete version.

## Local task

Store publishes both fields as a single Snapshot. Load returns a copy of one version. Both fields are initially zero in the zero value.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/05-debugging-and-measurement.md#l5-14)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Could a publication occur between separate reads of the two fields?
2. Alternate between two pairs of values, each of which sums to zero.
3. Keep the fields a reader needs together in one immutable version.

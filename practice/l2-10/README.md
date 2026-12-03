# L2-10 Build a lookup table on first use

GoPL 9.2 asks you to initialize a PopCount lookup table lazily. Then cache a square-root table with OnceValue and compare the results returned to callers.

## Local task

NewLookup returns a lazily initialized lookup function. Call build only on the first query and once per instance. Missing keys return 0.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/02-shared-state.md#l2-10)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. When does the initialization function first run?
2. Create the query function without calling it and count the builds.
3. All queries need to share the same initialization state.

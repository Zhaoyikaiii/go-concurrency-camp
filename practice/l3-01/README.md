# L3-01 Check websites concurrently

Change the serial CheckWebsites implementation to call an injected check function concurrently and return a map from URL to availability.

## Local task

Check calls probe concurrently and maps each URL to its result. Input URLs are unique. Empty input returns an empty map.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/03-pipelines-and-workers.md#l3-01)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Who writes the shared results map?
2. Make the slow probe wait for the fast probe to start.
3. Consider concurrent probing and writing shared results separately.

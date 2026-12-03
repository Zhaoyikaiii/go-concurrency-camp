# L4-09 Propagate request cancellation into storage

Write an HTTP handler backed by a slow store. Pass the request context to the store so it can abandon its work.

## Local task

Handler passes the request context to store and writes the response body on success. If the store returns an error after cancellation, leave the body empty and return.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/04-cancellation-and-limits.md#l4-09)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Does the store get the request context or a new context?
2. Have a fake store wait on Done and then cancel the request.
3. Trace cancellation from the HTTP boundary through every call.

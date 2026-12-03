# L3-20 Duplicate a stream

Implement tee so every input appears on both outputs. Support different reader speeds and context cancellation.

## Local task

Tee produces two receive-only streams. Normally both receive each item. Cancellation during any read or write must allow both outputs to close.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/03-pipelines-and-workers.md#l3-20)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Which outputs have already received the current item?
2. Start only one reader and then cancel.
3. Keep an exit path while waiting for the second reader too.

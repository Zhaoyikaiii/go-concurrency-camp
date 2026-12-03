# L5-12 Can double-checked locking publish a complete object?

Inspect the order of operations on the flag, the mutex, and the initializer in a custom Once. Analyze the data race on the flag and the possibility of returning early.

## Local task

Once.Do runs f only once per instance. Other calls may return only after the first call to f has finished.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/05-debugging-and-measurement.md#l5-12)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Does knowing that initialization started tell you that it finished?
2. Pause midway through initialization, then start a second reader.
3. Make the effects of initialization visible before publishing the completion flag.

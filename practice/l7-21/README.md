# L7-21 A bidirectional directory walker

One goroutine expands directories and emits paths. Another reads file information and sends newly discovered directories back. Design a protocol that makes progress even when both sides have items to send.

## Local task

Walk starts at root. list returns child directory and file names as full relative paths. Use a fixed positive number of workers to enumerate directories in parallel. Enumerate each directory at most once and return all files sorted by path.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/07-projects-and-labs.md#l7-21)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. The result of enumerating a directory may create more work.
2. Be ready both to dispatch directories and to receive results so neither side waits for the other to send.
3. Finish only when the queue is empty and no dispatched directory is awaiting a result.

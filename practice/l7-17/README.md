# L7-17 An overloaded HTTP work queue

Bound the admission queue and use a fixed worker count to handle connections. Return a busy response when the queue fills.

## Local task

NewQueue creates a fixed number of workers and a bounded waiting area. TrySubmit returns immediately with an admission decision. Rejected tasks never run. Stop drains and closes the queue. As an optional extension, have an HTTP handler return 503 when TrySubmit rejects a task.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/07-projects-and-labs.md#l7-17)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Count running and queued tasks separately.
2. Write the branch for an enqueue that cannot complete immediately.
3. Order shutdown and submission so a caller cannot send to a closed queue.

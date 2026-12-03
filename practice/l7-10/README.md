# L7-10 Pipeline a sequential image processor

Split the course's sequential image processor into read, transform, and write stages so different images can occupy different stages at once.

## Local task

Invert is a cancellable pipeline stage. Emit 255-v for each grayscale pixel, preserve pixel order within frames and frame order, and leave input contents intact. Close the output when downstream stops and the context is canceled.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/07-projects-and-labs.md#l7-10)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Start by checking every pixel of one frame.
2. If upstream still holds the input slice, allocate separate output storage.
3. Receiving from upstream and sending downstream can both block. Consider cancellation at both points.

# L5-17 Testing that a goroutine is still waiting

Test io.Pipe and io.Copy. While the write end remains open, the copy must keep waiting. After it closes, the complete result should arrive.

## Local task

CopyAsync copies from src to dst in the background and returns a completion channel carrying the final error. It must keep waiting while the source remains open.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/05-debugging-and-measurement.md#l5-17)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Does writing all currently available bytes to dst mean the copy has finished?
2. Check the completion notification before and after closing the write end of the pipe.
3. EOF on the source determines when the copy ends.

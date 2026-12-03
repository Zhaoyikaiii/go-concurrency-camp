# L1-20 Acknowledge a stop message

Send a sequence of messages followed by STOP. The receiver acknowledges completion. The initiator waits for this acknowledgement before returning.

## Local task

StopAfter receives messages in order and calls handle for each, including STOP. After handling STOP, close done and exit. Later messages need not be read.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/01-goroutines-and-channels.md#l1-20)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Is receiving STOP the same as finishing its handler?
2. Pause the callback handling STOP.
3. Send the completion notification after the final callback.

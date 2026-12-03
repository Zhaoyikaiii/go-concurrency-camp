# L7-27 A fault-tolerant key-value service

Complete Labs 4A–4C. Connect client requests to Raft commits, state-machine application, and replies to callers. Then introduce snapshots.

## Local task

The state machine receives a monotonically increasing request sequence for each client, starting at 1. A retry of the same sequence number returns its original result without appending again. Different clients can all append. Read returns the current string. The local tests cover replay of the most recent request.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/07-projects-and-labs.md#l7-27)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Track progress separately for each client.
2. Which result should a retry see if another client has written in the meantime?
3. Apply the write and record its deduplication information in the same state-machine update.

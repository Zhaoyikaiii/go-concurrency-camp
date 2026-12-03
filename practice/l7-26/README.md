# L7-26 Raft restarts and snapshots

Continue with Labs 3C and 3D. Recover the necessary state after restart, compact history with snapshots, and allow lagging nodes to catch up.

## Local task

Log starts at snapshot index 0, with the first log entry at index 1. Append adds an entry. Snapshot compacts through a given existing index and saves its term and state. Image exports an independent durable image and Restore loads it. Reject repeated or out-of-range compaction.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/07-projects-and-labs.md#l7-26)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Draw the correspondence between global log indexes and slice positions after compaction.
2. Persist the last index and term covered by the snapshot.
3. Check for shared slice backing storage on both export and restore.

# L7-28 Migrate shards while serving requests

Complete Labs 5A–5C. Migrate shards while serving requests, support recovery after a controller is interrupted, and allow controllers to compete to change configurations.

## Local task

Shard installs snapshots with increasing epochs. Reinstalling the same epoch succeeds idempotently. Reject older epochs. Put accepts only the current epoch and Get queries the active shard. Installed state must be independent of the caller's snapshot.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/07-projects-and-labs.md#l7-28)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Record a comparable configuration version for each migration.
2. When a retry for the same version arrives, the shard may already have accepted new writes.
3. Check the version, replace the snapshot, and handle application writes under the same synchronization boundary.

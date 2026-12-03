# L7-24 A versioned key-value store and distributed lock

Complete Lab 2. Use version numbers to decide whether concurrent Put operations can succeed. Then use Clerk.Get and Clerk.Put to implement mutual exclusion between clients.

## Local task

Implement conditional writes with versions. A missing key has version 0. Put writes and increments the version only on a match. Get returns the value and version. If two concurrent calls use the same old version, exactly one succeeds.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/07-projects-and-labs.md#l7-24)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Each key needs its own version.
2. Prevent another writer from intervening between the version check and the write.
3. Retry with the same version and observe the effect on a write that already succeeded.

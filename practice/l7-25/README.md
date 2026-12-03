# L7-25 Raft elections and replication

Complete Labs 3A and 3B. Handle heartbeats, votes, and log replication across nodes concurrently, while delivering committed entries to the application in order.

## Local task

Model a single Raft voter. RequestVote compares the candidate's term and the term and index of its last log entry. Vote for at most one candidate per term, allowing that candidate to retry. Advance the current term on seeing a higher term even if the vote is denied.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/07-projects-and-labs.md#l7-25)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Handle the RPC term before evaluating the freshness of the candidate's log.
2. Use the last entry's term as the primary key when comparing logs.
3. Remember which candidate received the vote in the current term. Consider a repeated RPC from an older candidate.

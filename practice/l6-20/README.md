# L6-20 Groups share a passage with limited capacity

Model a bathroom with capacity three that only one group may use at a time. Add a policy to prevent starvation when the other group keeps waiting. Also try a two-way rope bridge with capacity five.

## Local task

Passage.Use admits only members of one group at a time, up to capacity. Groups are numbered 0 and 1. Release a place when the callback returns. Fairness under continuous traffic is an extension.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/06-synchronization-puzzles.md#l6-20)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. What state represents remaining places for the current group and waiters from the next group?
2. Have two members of one group cooperate, then add someone from the other group.
3. Check capacity and mutual exclusion first, then define the handoff policy.

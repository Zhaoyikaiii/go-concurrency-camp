# L6-01 A reusable barrier

Have a fixed group of N participants repeat a task over several rounds. Before starting the next stage, each participant must wait for everyone to finish the current round.

## Local task

Implement Barrier.Wait as a reusable barrier for n participants. A permit from one round must never carry over to the next.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/06-synchronization-puzzles.md#l6-01)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. How does a waiting participant know which round it belongs to?
2. Make one participant enter the next round faster than the others every time.
3. Give each round its own generation number or notification.

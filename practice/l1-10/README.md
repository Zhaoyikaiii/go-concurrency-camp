# L1-10 Wait for both first steps

A and B each have a before and an after step. Allow either before step to run first. Each after step waits for the other participant's before step.

## Local task

Rendezvous provides Meet for two participants. Run each participant's before, wait until both before callbacks return, then run after.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/01-goroutines-and-channels.md#l1-10)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Which two events must each participant know about?
2. Release only A and check where it stops between before and after.
3. Separate announcing arrival from waiting for the other participant.

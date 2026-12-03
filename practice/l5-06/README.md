# L5-06 Reusing a WaitGroup across rounds

Compare the timing of a new Add after Done with the return of the previous Wait. Construct an example in which two rounds of work overlap.

## Local task

Rounds runs n tasks in each round and passes each callback its round number and worker number. The next round can begin only after all callbacks in the previous round return.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/05-debugging-and-measurement.md#l5-06)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Does Add for the new round happen before or after the previous Wait returns?
2. Hold the last callback of the first round open.
3. Separate registration, execution, and waiting for each round.

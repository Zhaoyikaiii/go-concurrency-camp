# L4-02 Time an entire command-line quiz

Read the questions and accept answers in order. Start the timer when the player confirms, and report the score when time runs out.

## Local task

Quiz compares answers with expected in order and returns the score. Return when all questions are answered, the input ends, or the overall time limit expires.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/04-cancellation-and-limits.md#l4-02)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Who can observe the deadline while waiting for the next answer?
2. Send only the first correct answer and leave the channel open.
3. Let both input and the timer determine whether to continue.

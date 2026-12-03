# L6-27 The last diner at the table

A departing diner must avoid leaving someone who is still eating alone. In the extension, diners also coordinate taking their seats after collecting food.

## Local task

Implement the departure phase. Enter marks the start of a meal. Finish marks the diner as finished and waits for permission to leave. A departure must not leave a single diner eating alone. Diners who have finished may leave together.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/06-synchronization-puzzles.md#l6-27)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Do you need separate counts for people still eating and those who have finished but are waiting to keep someone company?
2. With three diners, one may leave two behind. Who has to wait next?
3. Use the remaining diners and the people waiting to leave to decide whom to release.

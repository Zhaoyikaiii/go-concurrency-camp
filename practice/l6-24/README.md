# L6-24 A room under inspection

Coordinate students and a dean. The dean may enter an empty room or one with over 50 students. While inside, the dean blocks new students and cannot leave until the students have left.

## Local task

Implement Party.TryStudent, TryDean, and DeanOut as nonblocking state transitions. The dean can enter only when the room is empty or has over 50 students, must keep new students out, and can leave only once the room is empty.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/06-synchronization-puzzles.md#l6-24)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Which count triggers evacuation, 50 or 51?
2. While the dean is present, try a student arrival and a student departure separately.
3. Include the dean's state in every relevant admission decision.

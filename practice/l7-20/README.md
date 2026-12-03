# L7-20 Multiple robots in one room

Complete steps 2 and 3 of the Exercism Go exercise. Run the room and robots separately and use channels to report moves, collisions, logs, and final positions.

## Local task

Room is a rectangular grid of the given width and height. Add places a uniquely named robot in a valid empty square. Move advances one orthogonal step and atomically checks bounds and occupancy. Position returns a robot's location and whether it exists.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/07-projects-and-labs.md#l7-20)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Break a move into reading the old position, checking the target, and committing both occupancy changes.
2. Two robots may simultaneously see an empty square between them.
3. Use the same exclusive access for validation and commit. Retain the old position on failure.

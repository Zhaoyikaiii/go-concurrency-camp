# L6-28 A traffic-light intersection

Two roads share an intersection. The light starts green for road one. Use callbacks to change the light and let cars pass. Switch the light only when necessary.

## Local task

Light starts green for road 1. Cross(road,turn,pass) coordinates changing the light and crossing. Call turn only when switching roads.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/06-synchronization-puzzles.md#l6-28)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Could another car intervene between checking the light, changing it, and entering the intersection?
2. Test cars from roads 1, 1, 2, 2, 1 in that order.
3. Define the entire interval that must be protected for one crossing.

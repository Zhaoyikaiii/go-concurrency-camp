# L6-18 From one roller-coaster car to several

Start with a car of capacity C. Dispatch it only when full and load it again only after everyone gets off. Then allow several cars on the track at once.

## Local task

Model a station with several cars. Board records a car's departure order only when the car fills up. Unload may unload only the earliest car to depart and returns its passenger count. It returns zero if refused.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/06-synchronization-puzzles.md#l6-18)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. How does track entry order affect unloading?
2. Have the second car ask to unload first.
3. Track both the departure order and each car's state.

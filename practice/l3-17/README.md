# L3-17 A wall of clocks across time zones

In GoPL 8.1, clockwall reads several clock servers concurrently and updates a distinct display position for each region.

## Local task

Wall concurrently reads time-zone inputs and emits Tick values with Zone and Time. A paused zone leaves other zones free to update. Exit after all close.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/03-pipelines-and-workers.md#l3-17)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. If one zone stops reporting, who should still be able to proceed?
2. Have only one source update twice.
3. Attach the source to each reading before merging.

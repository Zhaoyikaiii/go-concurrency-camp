# L3-24 Disable an input when its player leaves

Monitor action streams for four players. Closing a stream removes that player. End the round when only one player remains.

## Local task

LastPlayer monitors multiple players' actions and closures, consumes actions and returns the index of the sole remaining player. The input contains at least one player.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/03-pipelines-and-workers.md#l3-24)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Can a departed player be counted again?
2. Close two empty streams and have another player act before leaving.
3. Handle data and closure separately, removing each input once its departure has been recorded.

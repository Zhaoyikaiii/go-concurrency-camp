# L3-22 Display only the latest temperature

Connect a high-frequency sensor to a low-frequency display. When the display is ready, deliver the most recently received sample. Intermediate readings may be skipped.

## Local task

Latest receives measurements and delivers the most recently received value when the display is ready. Produce no output before the first measurement. Close the output when input closes and stop redisplaying values.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/03-pipelines-and-workers.md#l3-22)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Can the output case be ready before the first reading?
2. Let the sensor update three times before starting the display.
3. Keep the latest measurement in the relay and enable sending according to its state.

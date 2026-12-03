# L4-22 Rate-limit by key

Give each client an independent quota. In the IP-address variant, one IP may succeed only once in a three-minute window.

## Local task

Limiter.Allow(key,now) admits each key once per window, measured from its last successful request. Keys are independent.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/04-cancellation-and-limits.md#l4-22)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Can another request intervene between checking and recording the last time?
2. Give every request the same fake time.
3. Make the check and update take effect together for each key.

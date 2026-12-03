# L2-13 Wake all waiting readers

Several goroutines wait for configuration data. Use a condition variable to notify them of one update and handle readers that arrive later.

## Local task

Config publishes one string. Wait blocks until Publish(value). Every reader, whether early or late, receives the same value.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/02-shared-state.md#l2-13)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. What can a reader inspect if it arrives after the notification?
2. Start three readers early and one late, recording their results.
3. Combine a persistent published state with the broadcast event.

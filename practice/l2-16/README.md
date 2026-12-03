# L2-16 A one-shot barrier

Implement an N-party barrier. Each arriving participant waits until the entire group has arrived.

## Local task

NewBarrier(n) creates a one-shot barrier for n>=1. Each participant calls Arrive once. All may return after everyone arrives.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/02-shared-state.md#l2-16)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Which arrival can release the group?
2. Test groups of one and three.
3. Have the last participant update a state that everyone can observe.

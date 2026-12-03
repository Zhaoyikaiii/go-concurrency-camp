# L5-05 Copying a struct with a locked mutex

Consider a struct that contains a counter and an embedded Mutex. Predict what happens when it is copied by value and Lock is called on the copy.

## Local task

CounterHandle can be copied by value. All copies of a handle created by NewHandle must share both the count and its synchronization state.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/05-debugging-and-measurement.md#l5-05)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. What gets copied with the handle: the lock or a reference to shared state?
2. Increment once, copy the handle, then update the count through both copies.
3. Give the data and the lock that protects it the same sharing scope.

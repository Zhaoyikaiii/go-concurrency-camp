# L1-16 Close two inputs independently

Give each producer its own channel. Read both in one for-select loop and record the source alongside each number.

## Local task

CombineTagged reads two independent inputs, tagging the left as 0 and the right as 1. Close the output once both are drained.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/01-goroutines-and-channels.md#l1-16)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Is a receive from a closed channel still ready?
2. Close one side and delay sends on the other.
3. Track each input's live state separately.

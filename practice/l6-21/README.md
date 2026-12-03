# L6-21 Give passage to the majority

Two groups share a path that several members of one group can use together. When the waiting side becomes the majority, close admission for the current side, drain the path, and hand it over.

## Local task

Implement a gate that hands off to the majority. Queue registers a waiter and TryEnter serves only registered waiters. While one group is inside, stop admitting it if the other group's waiters outnumber its occupants and waiters combined. Once empty, admit the larger waiting group first.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/06-synchronization-puzzles.md#l6-21)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. After stopping admissions, what must happen before the new group can enter?
2. Make the waiting side outnumber the current side by just one.
3. Keep an explicit draining phase during the handoff.

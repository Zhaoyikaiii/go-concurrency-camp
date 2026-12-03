# L6-05 Model a channel with condition variables

Implement Send and Receive with a lock, condition variables, and a queue. A positive capacity allows buffering. At zero capacity the sender must hand the value to a receiver.

## Local task

Implement an integer Channel with condition variables. A positive capacity provides a FIFO buffer. At zero capacity each Send must rendezvous with a Receive.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/06-synchronization-puzzles.md#l6-05)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Can the condition “the queue is not full” ever hold at zero capacity?
2. Start only a sender and check that it cannot return before a receiver arrives.
3. Define the completion condition separately for buffered operations and for a rendezvous.

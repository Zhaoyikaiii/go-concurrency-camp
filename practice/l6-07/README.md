# L6-07 A mutual-exclusion gate with bounded waiting

Using the book's assumptions about semaphores, design mutual exclusion with bounded waiting. Argue separately that at most one participant is inside and that each waiter eventually gets a turn.

## Local task

Implement a FIFO TicketGate. Take issues increasing ticket numbers. Enter(ticket,f) runs f exclusively in ticket order, then hands the turn to the next ticket. Discuss the assumptions needed for bounded waiting.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/06-synchronization-puzzles.md#l6-07)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Should entry depend on ticket number or on who can grab the lock fastest?
2. Have the holder of the last ticket attempt entry first.
3. Advance the ticket being served after its holder finishes.

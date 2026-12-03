# L4-16 Start or time out a game lobby

Start a game for everyone when enough players arrive. If the lobby times out first, release all waiting players.

## Local task

Lobby waits for n players. All Join calls, early or late, share one result. Return false if the deadline set at creation expires first and true if the game starts.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/04-cancellation-and-limits.md#l4-16)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Could one game be reported as both started and cancelled?
2. Expire the timer when the lobby is one player short.
3. Record the outcome once and broadcast it to everyone.

# L1-08 Play ping-pong with a number

Two goroutines pass an integer over one unbuffered channel. Increment it at every catch and finish at 10.

## Local task

PingPong calls two players' catch callbacks alternately for values 1 through n, starting with player 0. For n=0 finish immediately. No callbacks may run after return.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/01-goroutines-and-channels.md#l1-08)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Who needs to receive from the last player to catch the ball?
2. Simulate a game with one catch, then two.
3. Track who holds the token and let both players observe the end of the game.

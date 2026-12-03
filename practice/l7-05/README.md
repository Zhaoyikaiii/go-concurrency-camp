# L7-05 Clean up idle connections

First disconnect an echo client after ten seconds without input. Then give each chat client its own idle timer.

## Local task

IdleSet stores each client's most recent activity time. Touch registers or renews a client. Expire(now,ttl) removes clients idle for at least ttl and returns their names in sorted order. The caller supplies the time.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/07-projects-and-labs.md#l7-05)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Decide what happens when the expiration time equals now.
2. Store the most recent activity time per client.
3. Check expiry and remove the client using the same protected state.

# L7-03 Chat room membership and nicknames

Add a membership roster and login nicknames to the chat server. Handle arrivals, messages, departures, and repeated queries.

## Local task

Make the zero value of Chat usable. Join registers a unique nickname and returns the sorted roster after entry. Say formats an online member's message as “nickname: message”. Leave removes the member and Roster returns a sorted snapshot.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/07-projects-and-labs.md#l7-03)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Distinguish membership from an individual message.
2. Take a roster snapshot at one instant, then sort it by nickname.
3. Check that testing a nickname for uniqueness and registering it form one indivisible operation.

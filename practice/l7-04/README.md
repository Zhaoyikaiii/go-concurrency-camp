# L7-04 Handle slow subscribers

Implement broadcast, subscription, and unsubscription. A slow client may miss a message while fast clients continue to receive broadcasts.

## Local task

Give each Broker subscriber its own bounded buffer. Publishing must never wait for a slow subscriber. Drop that subscriber's new message if its buffer is full. Unsubscribing closes the corresponding channel and may overlap with publication.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/07-projects-and-labs.md#l7-04)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Start with an independent queue for each subscriber.
2. When one queue fills, publishing still needs to reach the next queue.
3. Decide who may close a queue so it cannot close between a publisher obtaining it and sending.

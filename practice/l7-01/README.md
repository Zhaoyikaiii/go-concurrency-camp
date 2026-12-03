# L7-01 Half-close an echo connection

In GoPL 8.3 the client closes the TCP write side at end of standard input and keeps reading. In 8.4 the server waits for the echo tasks it dispatched before closing its own write side.

## Local task

Implement EchoSession. Copy input to the connection and call CloseWrite exactly once after sending. Concurrently copy the peer's echoes to the output until EOF. The tests use two pairs of in-memory pipes to simulate a full-duplex connection.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/07-projects-and-labs.md#l7-01)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. The peer may wait for input EOF before finishing, but it can send echoes before then.
2. After closing the write side, check that the read side remains usable.
3. Overlap the two directions of copying. Decide who reports errors and who waits for the final copy.

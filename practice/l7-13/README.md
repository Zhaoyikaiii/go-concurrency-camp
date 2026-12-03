# L7-13 Expire concurrent sessions

Have request handlers update last activity while a background task periodically removes inactive sessions. Use the original exercise's activity and cleanup deadlines.

## Local task

Sessions.Touch records an active session. Sweep removes sessions whose last update was at least ttl ago and returns the number removed. Has tests current membership. Renewal, sweeping, and lookup may run concurrently.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/07-projects-and-labs.md#l7-13)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Record the last activity time and perform cleanup in the sweep.
2. A session could have been renewed after a sweep observed that it was expired.
3. Check the timestamp and remove the session using a consistent view of the state.

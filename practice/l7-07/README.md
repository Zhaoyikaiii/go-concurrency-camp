# L7-07 Report disk usage separately for each root

GoPL 8.9 asks you to traverse several starting directories at once and periodically display each root's own total.

## Local task

Usage calls scan concurrently for each distinct root name. A scan can emit file sizes multiple times. Each time, Usage sends the root's current cumulative byte count to the output. Roots progress independently, and the output closes after the scans finish.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/07-projects-and-labs.md#l7-07)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Start each root independently.
2. Keep each increment and its running total with the same root.
3. Close the output exactly once, after the last scan exits.

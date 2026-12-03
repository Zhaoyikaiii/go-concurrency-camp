# L3-11 Build a fixed-size worker pool

Start only W worker goroutines. Have them take jobs from one queue and finish after collecting every result. Extend this to deliver results in submission order.

## Local task

Implement Pool with w workers processing integer jobs, where w>=1. Fill available slots whenever work can run in parallel and return results in submission order.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/03-pipelines-and-workers.md#l3-11)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Does peak concurrency depend on the number of workers or the number of jobs?
2. Block every started job, then count how many started.
3. Keep the original index when assigning work and storing each result.

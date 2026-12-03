# L7-23 Distribute MapReduce tasks across processes

Complete MIT 6.5840 Lab 1. Have the coordinator handle concurrent worker requests, completion reports, and task reassignment.

## Local task

Implement task leases for a MapReduce coordinator. Assign chooses an unfinished task without a valid lease in task-number order. Reassign a task after its lease expires. Finish succeeds only once and only for the task's current attempt number. See the course for the full multiprocess and RPC requirements and acceptance tests.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/07-projects-and-labs.md#l7-23)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Draw the unassigned, leased, and completed states.
2. Change the attempt identifier every time the same task is reassigned.
3. When processing completion, check the task, attempt number, and current state together.

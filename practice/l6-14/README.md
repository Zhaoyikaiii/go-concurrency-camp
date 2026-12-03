# L6-14 The sleeping barber

Model one barber, a limited waiting area, and arriving customers. Customers may leave when the shop is full. Then require service in arrival order.

## Local task

Implement the waiting room. Enter(id) immediately refuses a customer when full. Next waits for customers and serves them in queue order. After closure, drain the waiting queue. Capacity counts waiting seats only.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/06-synchronization-puzzles.md#l6-14)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Does someone getting a haircut occupy the same capacity as someone still waiting?
2. Have the barber call Next in an empty shop, then admit the first customer.
3. Define the precise points at which a customer joins and leaves the queue.

# L6-15 Multiple barbers, a sofa, and a cash register

Model Hilzer's barbershop with three barber chairs, four sofa seats, and a single checkout. Customers progress from standing to the sofa, a haircut, and payment.

## Local task

Implement admission and sofa scheduling for Hilzer's shop. Enter(id) caps the shop at 20 people, seats the first four on the sofa, and queues the rest standing. SeatNext takes the longest-waiting customer on the sofa and fills the vacancy. Leave frees a place in the shop.

## Exercise files

[Simplified Chinese](README.zh-CN.md)

[Edit the implementation](exercise.go) · [Read the tests](exercise_test.go) · [Original exercise and extended criteria](../../exercises/06-synchronization-puzzles.md#l6-15)

In this directory, run `go test -count=1 .`. Once the tests pass, run `go test -race -count=3 .`.

## Hints

1. Does the total in the shop change when someone moves from the sofa to a barber chair?
2. Have the 21st customer try again after the first six have left the sofa.
3. Track total occupancy and the order of both queues separately.

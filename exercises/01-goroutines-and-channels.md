# L1 Goroutines and channels

[Course overview](../README.md) · [Next level](02-shared-state.md) · [Source index](../SOURCES.md) · [Simplified Chinese](01-goroutines-and-channels.zh-CN.md)

**Prerequisites**  Write functions and loops, use slices and run a Go program.

**Completion criteria**  Use messages to establish ordering. Explain buffering, closure and nil channels, and let both senders and receivers finish.

**Start with these 4 exercises**  [Return a sum through a channel](#l1-02) → [Play ping-pong with a number](#l1-08) → [Share one output between two producers](#l1-15) → [Equivalent binary trees](#l1-17)

## Starting goroutines, waiting and passing values

<a id="l1-01"></a>

### L1-01 Wait for two counters to finish

Start two goroutines. Have one count from 0 to 100 and the other from 100 to 0. Label each one's output and have main wait until both finish.

**Acceptance criteria**  Separate the output by counter. Each group must contain 101 entries in order, even after changing GOMAXPROCS.

[Open the local TDD exercise](../practice/l1-01/README.md)

[Ardan Labs · goroutines 1](https://github.com/ardanlabs/gotraining/blob/b906d60a4f9174d4953f258c849fa8e881a142e6/topics/go/concurrency/goroutines/exercises/template1/template1.go) · [Golings · concurrent1](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/concurrent/concurrent1/main_test.go) · [Hugo Cruz · exercise 1](https://github.com/Hugo-cruz/golang-concurrency-exercises/blob/3f0ff5ee6de27a7f451af9975b655ca423cca4b2/README.md#L19)

<a id="l1-02"></a>

### L1-02 Return a sum through a channel

Have a goroutine add two integers and send the sum to its caller over an unbuffered channel.

**Acceptance criteria**  Inputs 1 and 2 produce 3. The operation finishes whichever side starts first.

[Open the local TDD exercise](../practice/l1-02/README.md)

[Learnly · 02-channel/01-channel](https://github.com/andcloudio/go-concurrency-exercises/blob/96592113a1f4a4c498e1efb60ddb2325d6ce2b3b/01-exercise/02-channel/01-channel/main.go) · [Hugo Cruz · exercise 2](https://github.com/Hugo-cruz/golang-concurrency-exercises/blob/3f0ff5ee6de27a7f451af9975b655ca423cca4b2/README.md#L23)

<a id="l1-03"></a>

### L1-03 Send 0 through 5 and finish

Have a producer send six numbers in order and a consumer receive them with range. Then try an empty input slice.

**Acceptance criteria**  For nonempty input, receive every number from 0 to 5 once. In both cases, the consumer finishes on its own.

[Open the local TDD exercise](../practice/l1-03/README.md)

[Learnly · 02-channel/02-channel](https://github.com/andcloudio/go-concurrency-exercises/blob/96592113a1f4a4c498e1efb60ddb2325d6ce2b3b/01-exercise/02-channel/02-channel/main.go) · [Golings · concurrent3](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/concurrent/concurrent3/main_test.go) · [Go concurrency exercises · RangeOverChannel](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/01_channel_semantics.go#L84)

<a id="l1-04"></a>

### L1-04 Find the exact buffer capacity

Send N numbers from one goroutine before reading them back. Vary the buffer capacity and identify the first send that must wait for a reader.

**Acceptance criteria**  With N=3, try capacities 2 and 3. Unblock the sender with a controlled receive and check that reads follow write order.

[Open the local TDD exercise](../practice/l1-04/README.md)

[Golings · channels1](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/channels/channels1/main_test.go) · [Go concurrency exercises · BufferFullDemo](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/01_channel_semantics.go#L55)

<a id="l1-05"></a>

### L1-05 Read from a closed channel

Send an integer zero to a buffered channel, then close it. Record the value and ok flag for two successive receives. Explain what another send would do.

**Acceptance criteria**  Distinguish the queued zero from the zero value delivered after draining the channel. Repeat with strings or slices and record their zero values.

[Open the local TDD exercise](../practice/l1-05/README.md)

[interview-go · Q018](https://github.com/lifei6671/interview-go/blob/ac017e269c91983889f4dbd392c6318435f4239f/question/q018.md) · [Go concurrency exercises · ClosedChannelReceive](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/01_channel_semantics.go#L70) · [Cutajar 7.2 (strings) · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter7/exercise7.2a/closing.go) · [Cutajar 7.2 (slices) · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter7/exercise7.2b/closing.go)

<a id="l1-06"></a>

### L1-06 Relay messages with directional channels

Split the work into generator, relay and receiver functions. Use channel direction in parameters and return types to express each function's permissions.

**Acceptance criteria**  Both strings reach the destination. The compiler rejects sending through a receive-only parameter.

[Open the local TDD exercise](../practice/l1-06/README.md)

[Learnly · 02-channel/04-channel](https://github.com/andcloudio/go-concurrency-exercises/blob/96592113a1f4a4c498e1efb60ddb2325d6ce2b3b/01-exercise/02-channel/04-channel/main.go) · [Golings · channels2](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/channels/channels2/main_test.go)

<a id="l1-07"></a>

### L1-07 Return a generator's output

Design a function that returns a receive-only channel. The caller can start ranging over it immediately and the producer ends the stream.

**Acceptance criteria**  Pass zero values, then three values. Both loops finish without the consumer knowing the length in advance.

[Open the local TDD exercise](../practice/l1-07/README.md)

[Learnly · 02-channel/05-channel](https://github.com/andcloudio/go-concurrency-exercises/blob/96592113a1f4a4c498e1efb60ddb2325d6ce2b3b/01-exercise/02-channel/05-channel/main.go)

<a id="l1-08"></a>

### L1-08 Play ping-pong with a number

Two goroutines pass an integer over one unbuffered channel. Increment it at every catch and finish at 10.

**Acceptance criteria**  The catch log alternates strictly and contains the final value once. Both goroutines signal their exit.

[Open the local TDD exercise](../practice/l1-08/README.md)

[Ardan Labs · channels 1](https://github.com/ardanlabs/gotraining/blob/b906d60a4f9174d4953f258c849fa8e881a142e6/topics/go/concurrency/channels/exercises/template1/template1.go)

## From a single handshake to multiplexed communication

<a id="l1-09"></a>

### L1-09 Run three callbacks in order

Call first, second and third from separate goroutines. Coordinate them so their callbacks run in that order regardless of startup order.

**Acceptance criteria**  Try all six permutations of startup order. Every trace reads first, second, third.

[Open the local TDD exercise](../practice/l1-09/README.md)

[LeetCode 1114 · Go port](https://leetcode.cn/problems/print-in-order/) · [Semaphore puzzles · Signaling](https://allendowney.github.io/LittleBookOfSemaphores/sections/signaling.html)

<a id="l1-10"></a>

### L1-10 Wait for both first steps

A and B each have a before and an after step. Allow either before step to run first. Each after step waits for the other participant's before step.

**Acceptance criteria**  Release A first, then try releasing B first. Use the event log to verify both cross-goroutine ordering requirements.

[Open the local TDD exercise](../practice/l1-10/README.md)

[Semaphore puzzles · Rendezvous](https://allendowney.github.io/LittleBookOfSemaphores/sections/rendezvous.html)

<a id="l1-11"></a>

### L1-11 Alternate Foo and Bar

Give two goroutines distinct print callbacks, each called n times. Try the Chinese variant that prints two digits and two letters per round.

**Acceptance criteria**  For n=3 the result is exactly foobarfoobarfoobar. The example in the Chinese source begins with 12AB34CD and ends with 2526YZ2728.

[Open the local TDD exercise](../practice/l1-11/README.md)

[LeetCode 1115 · Go port](https://leetcode.cn/problems/print-foobar-alternately/) · [interview-go · Q001](https://github.com/lifei6671/interview-go/blob/ac017e269c91983889f4dbd392c6318435f4239f/question/q001.md)

<a id="l1-12"></a>

### L1-12 Read the first ready input

Use select to wait for a value on either of two channels and return the value received.

**Acceptance criteria**  Test with only the left side ready, then only the right. Accept either valid result when both are ready.

[Open the local TDD exercise](../practice/l1-12/README.md)

[Golings · select1](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/select/select1/main_test.go) · [Go concurrency exercises · FirstResponse](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/03_select.go#L36) · [Hugo Cruz · exercise 5](https://github.com/Hugo-cruz/golang-concurrency-exercises/blob/3f0ff5ee6de27a7f451af9975b655ca423cca4b2/README.md#L35)

<a id="l1-13"></a>

### L1-13 Attempt a single send or receive

Write TrySend and TryReceive. Return a status immediately if the operation cannot proceed, preserving the element type's zero value as valid data.

**Acceptance criteria**  Test an empty buffer, a full buffer and a buffer containing a single zero. Every call returns immediately.

[Open the local TDD exercise](../practice/l1-13/README.md)

[Golings · select3](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/select/select3/main_test.go) · [Go concurrency exercises · TrySend](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/03_select.go#L101) · [Go concurrency exercises · TryReceive](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/03_select.go#L110)

<a id="l1-14"></a>

### L1-14 Trace a select with a nil channel

Open the original exercise and cover the answer. For each iteration, record the buffer contents, the ready cases and what changes when the channel variable becomes nil.

**Acceptance criteria**  Predict the printed sequence, then run the code and compare. Explain why each case was selected.

[Open the local TDD exercise](../practice/l1-14/README.md)

[Go 101 · Channel 1](https://go101.org/quizzes/channel-1.html)

<a id="l1-15"></a>

### L1-15 Share one output between two producers

Have two producers send ten numbers each to one channel and a third goroutine consume them. Decide who can close the shared output.

**Acceptance criteria**  The log contains 20 receives. Either producer may finish first and the other can still send. The function returns only after consumption ends.

[Open the local TDD exercise](../practice/l1-15/README.md)

[Learning Go, chapter 12, exercise 1](https://github.com/learning-go-book-2e/ch12/blob/08720ea422a3c0f0076ed6efc11147687f47163d/exercise_solutions/ex1/main.go) · [Golings · safety3](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/goroutine_safety/safety3/main_test.go)

<a id="l1-16"></a>

### L1-16 Close two inputs independently

Give each producer its own channel. Read both in one for-select loop and record the source alongside each number.

**Acceptance criteria**  Close the left side first and keep receiving on the right. Receive ten numbers per source with no extra zero values.

[Open the local TDD exercise](../practice/l1-16/README.md)

[Learning Go, chapter 12, exercise 2](https://github.com/learning-go-book-2e/ch12/blob/08720ea422a3c0f0076ed6efc11147687f47163d/exercise_solutions/ex2/main.go)

<a id="l1-17"></a>

### L1-17 Equivalent binary trees

Write Walk to send the in-order traversal of a binary search tree. Write Same to compare the value sequences of two trees.

**Acceptance criteria**  Different shapes with the same value sequence compare true. Different values or lengths compare false. Both traversal goroutines can exit after an early mismatch.

[Open the local TDD exercise](../practice/l1-17/README.md)

[Go Tour · Equivalent Binary Trees](https://go.dev/tour/concurrency/8)

<a id="l1-18"></a>

### L1-18 Collect 100 concurrently generated numbers

Have each of 100 goroutines generate a number. Let every sender finish before main collects the results. Use the smallest buffer that permits this.

**Acceptance criteria**  All 100 sends complete while reads are paused. Collect 100 results, allowing duplicate random values.

[Open the local TDD exercise](../practice/l1-18/README.md)

[Ardan Labs · channels 2](https://github.com/ardanlabs/gotraining/blob/b906d60a4f9174d4953f258c849fa8e881a142e6/topics/go/concurrency/channels/exercises/template2/template2.go)

<a id="l1-19"></a>

### L1-19 Count messages after filtering

Start up to 100 producers, each generating an integer. Send only odd values and let the receiver determine when the stream ends.

**Acceptance criteria**  Replace randomness with fixed all-even, all-odd and mixed inputs. Check both the count and the values.

[Open the local TDD exercise](../practice/l1-19/README.md)

[Ardan Labs · channels 3](https://github.com/ardanlabs/gotraining/blob/b906d60a4f9174d4953f258c849fa8e881a142e6/topics/go/concurrency/channels/exercises/template3/template3.go)

<a id="l1-20"></a>

### L1-20 Acknowledge a stop message

Send a sequence of messages followed by STOP. The receiver acknowledges completion. The initiator waits for this acknowledgement before returning.

**Acceptance criteria**  Pause the receiver while it handles the final message. The initiator must still be waiting. Release the receiver and check that both sides finish.

[Open the local TDD exercise](../practice/l1-20/README.md)

[Cutajar 7.1 · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter7/exercise7.1/messagepassingstop.go)

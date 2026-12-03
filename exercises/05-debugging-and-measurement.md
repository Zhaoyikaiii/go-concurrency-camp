# L5 Races, deadlocks, leaks and performance measurement

[Course overview](../README.md) · [Previous level](04-cancellation-and-limits.md) · [Next level](06-synchronization-puzzles.md) · [Source index](../SOURCES.md) · [Simplified Chinese](05-debugging-and-measurement.zh-CN.md)

**Prerequisites**  Design cancellation paths and write basic tests for concurrent functions.

**Completion criteria**  Explain failures using a specific interleaving. Show tests, race reports, profiles or benchmarks from before and after the fix.

**Start with these 5 exercises**  [Which iteration owns the loop variable?](#l5-01) → [A WaitGroup and a full results channel](#l5-07) → [Which write does an unbuffered handshake make visible?](#l5-11) → [Testing a deadline with virtual time](#l5-16) → [Partitioning CPU-bound work](#l5-19)

## Predict the outcome and locate blocking operations

<a id="l5-01"></a>

### L5-01 Which iteration owns the loop variable?

Predict what the goroutines in the linked Chinese exercise will read from the loop variable, then make main wait explicitly for them. Compare declaring the variable with := in the loop and assigning to a variable declared outside it.

**Acceptance criteria**  Compare the results with go 1.21 and go 1.22 in go.mod. Explain which differences come from scheduling and which come from a race on a shared variable.

[Open the local TDD exercise](../practice/l5-01/README.md)

[Li Wenzhou · goroutine exercise](https://liwenzhou.com/posts/go/concurrence/#%E7%BB%83%E4%B9%A0%E9%A2%98) · [Smallnest quiz · exercise 13](https://colobu.com/2019/04/28/go-concurrency-quizzes/#13-goroutine)

<a id="l5-02"></a>

### L5-02 One nil channel, three operations

Predict what happens when you send to, receive from, or close a nil channel. Consider when a goroutine's arguments are evaluated relative to a later assignment.

**Acceptance criteria**  In each of the two linked exercises, identify the statements that block, panic, or might race. Verify the fix by initializing the channel before passing it as an argument.

[Open the local TDD exercise](../practice/l5-02/README.md)

[Smallnest quiz · exercise 7](https://colobu.com/2019/04/28/go-concurrency-quizzes/#7-channel) · [Smallnest quiz · exercise 8](https://colobu.com/2019/04/28/go-concurrency-quizzes/#8-channel)

<a id="l5-03"></a>

### L5-03 Locking the same mutex twice in a call chain

Trace the calls from A to B to C. Mark where the mutex is held and who can release it before C starts.

**Acceptance criteria**  Show which operation is waiting for which. After restructuring the critical section, A, B, and C should each run once and the program should return.

[Open the local TDD exercise](../practice/l5-03/README.md)

[Smallnest quiz · exercise 1](https://colobu.com/2019/04/28/go-concurrency-quizzes/#1-Mutex) · [Go concurrency exercises · FixMutexRecursive](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/14_deadlocks.go#L132)

<a id="l5-04"></a>

### L5-04 Taking a second read lock while a writer waits

A reader holds an RLock and calls code that takes another RLock. A writer is already queued. Trace that execution order.

**Acceptance criteria**  Use channels to control the order. Identify the three operations involved in the wait, then make both the read and write paths complete.

[Open the local TDD exercise](../practice/l5-04/README.md)

[Smallnest quiz · exercise 2](https://colobu.com/2019/04/28/go-concurrency-quizzes/#2-RWMutex)

<a id="l5-05"></a>

### L5-05 Copying a struct with a locked mutex

Consider a struct that contains a counter and an embedded Mutex. Predict what happens when it is copied by value and Lock is called on the copy.

**Acceptance criteria**  Explain the lock state carried by each value. After the fix, run go vet and check that callers operate on the same protected object.

[Open the local TDD exercise](../practice/l5-05/README.md)

[Smallnest quiz · exercise 5](https://colobu.com/2019/04/28/go-concurrency-quizzes/#5-Mutex)

<a id="l5-06"></a>

### L5-06 Reusing a WaitGroup across rounds

Compare the timing of a new Add after Done with the return of the previous Wait. Construct an example in which two rounds of work overlap.

**Acceptance criteria**  Draw an execution order that violates the reuse rules. After the fix, the next round must wait until the current round has fully finished before reusing its counter.

[Open the local TDD exercise](../practice/l5-06/README.md)

[Smallnest quiz · exercise 3](https://colobu.com/2019/04/28/go-concurrency-quizzes/#3-Waitgroup) · [Go concurrency exercises · WaitGroupReuse](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/04_waitgroup.go#L87)

<a id="l5-07"></a>

### L5-07 A WaitGroup and a full results channel

Workers send to an unbuffered or small results channel. The main goroutine calls Wait before receiving. Trace the dependencies that cause some capacities to deadlock.

**Acceptance criteria**  Test capacities of 0, 1, and a value smaller than the task count. After the fix, collect every result and check that all workers exit.

[Open the local TDD exercise](../practice/l5-07/README.md)

[Go concurrency exercises · FixChannelWaitGroup](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/14_deadlocks.go#L206) · [Hugo Cruz · exercise 9](https://github.com/Hugo-cruz/golang-concurrency-exercises/blob/3f0ff5ee6de27a7f451af9975b655ca423cca4b2/README.md#L51)

## Data races and visibility

<a id="l5-08"></a>

### L5-08 What gets lost in concurrent appends?

Find the race in a slice shared by several goroutines that append to it. Identify who modifies the underlying array and who modifies the slice header.

**Acceptance criteria**  Give every item a unique ID. After the fix, verify the set of IDs and the count. Run the test with all workers active under -race.

[Open the local TDD exercise](../practice/l5-08/README.md)

[Ardan Labs · data_race 1](https://github.com/ardanlabs/gotraining/blob/b906d60a4f9174d4953f258c849fa8e881a142e6/topics/go/concurrency/data_race/exercises/template1/template1.go) · [Go concurrency exercises · RaceSliceFix](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/13_race_conditions.go#L68)

<a id="l5-09"></a>

### L5-09 A map that locks only writes

Review Get, Put, and Len in a custom Map. Write a test in which readers repeatedly call Len while a writer keeps calling Put.

**Acceptance criteria**  Identify both conflicting accesses in the race report. Run the same workload after the fix and check that the final Len equals the number of distinct keys inserted.

[Open the local TDD exercise](../practice/l5-09/README.md)

[Smallnest quiz · exercise 11](https://colobu.com/2019/04/28/go-concurrency-quizzes/#11-%E8%87%AA%E5%AE%9A%E4%B9%89Map)

<a id="l5-10"></a>

### L5-10 Two workers claim the same ID

Starting with 1, several goroutines find the next empty array slot and fill it with the next sequential ID. Examine the entire operation of finding and claiming a slot.

**Acceptance criteria**  After 100 callers finish, the 101 slots must contain the entire sequence. Run the race detector on the search, the write, and the main goroutine's wait.

[Open the local TDD exercise](../practice/l5-10/README.md)

[Cutajar 3.3 · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter3/exercise3.3/waitfornextnum.go) · [Semaphore puzzles · Mutex checker problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/mutex-checker-problem.html)

<a id="l5-11"></a>

### L5-11 Which write does an unbuffered handshake make visible?

In the original exercise, the worker updates a variable before receiving a signal. The main goroutine reads the variable after its send completes. Draw the ordering under the Go memory model.

**Acceptance criteria**  Explain why the update is visible with an unbuffered channel. Change the capacity to 1, identify the ordering edge that disappears, and restore the guarantee with explicit synchronization.

[Open the local TDD exercise](../practice/l5-11/README.md)

[Smallnest quiz · exercise 10](https://colobu.com/2019/04/28/go-concurrency-quizzes/#10-happens-before) · [Go concurrency exercises · UnbufferedChannelOrder](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/19_memory_model.go#L138)

<a id="l5-12"></a>

### L5-12 Can double-checked locking publish a complete object?

Inspect the order of operations on the flag, the mutex, and the initializer in a custom Once. Analyze the data race on the flag and the possibility of returning early.

**Acceptance criteria**  Pause the initializer partway through and let a second caller arrive. In the safe version, every caller must see a fully initialized object when it returns.

[Open the local TDD exercise](../practice/l5-12/README.md)

[Smallnest quiz · exercise 4](https://colobu.com/2019/04/28/go-concurrency-quizzes/#4-%E5%8F%8C%E6%A3%80%E6%9F%A5%E5%AE%9E%E7%8E%B0%E5%8D%95%E4%BE%8B) · [Go concurrency exercises · SafePublish](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/19_memory_model.go#L314)

<a id="l5-13"></a>

### L5-13 An accidentally shared error variable

In the file-writing example from the Go race detector documentation, find both goroutines' accesses to the same err variable. Rewrite each error-handling path.

**Acceptance criteria**  Trigger both writes with temporary local files or a fake writer. The fix must still report errors from either write and pass -race.

[Open the local TDD exercise](../practice/l5-13/README.md)

[adapted from the official example · race detection · error variable](https://go.dev/doc/articles/race_detector#Accidentally_shared_variable)

<a id="l5-14"></a>

### L5-14 Replacing a configuration snapshot atomically

Publish a configuration with interdependent fields. Each read must return one complete version.

**Acceptance criteria**  Alternate between two known configurations. Across many reads, check that no snapshot mixes their fields and that previously obtained snapshots retain their values.

[Open the local TDD exercise](../practice/l5-14/README.md)

[Go concurrency exercises · NewConfigStore](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/07_atomic.go#L134)

<a id="l5-15"></a>

### L5-15 Recognizing abandoned senders

Read only the first result from a group of goroutines, then stop consuming. Trace where the remaining senders can get stuck.

**Acceptance criteria**  Let the losing tasks finish after the requester returns. Collect an exit notification from every sender and cover cancellation both before and during a send.

[Open the local TDD exercise](../practice/l5-15/README.md)

[Go concurrency exercises · FetchFirstSafe](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/15_goroutine_leaks.go#L82)

## Repeatable tests and performance measurement

<a id="l5-16"></a>

### L5-16 Testing a deadline with virtual time

Test a context deadline inside testing/synctest.Test. Call Wait to let asynchronous work triggered by the clock settle.

**Acceptance criteria**  Advance to one nanosecond before the deadline and check that the context is still active. Advance one more nanosecond and observe DeadlineExceeded. Requires Go 1.25 or later.

[Open the local TDD exercise](../practice/l5-16/README.md)

[adapted from the official example · testing/synctest · deadline](https://go.dev/blog/testing-time#testing-with-synctest) · [Golings · synctest2](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/synctest/synctest2/main_test.go)

<a id="l5-17"></a>

### L5-17 Testing that a goroutine is still waiting

Test io.Pipe and io.Copy. While the write end remains open, the copy must keep waiting. After it closes, the complete result should arrive.

**Acceptance criteria**  Use synctest.Wait to reach a stable point before checking. Verify that the copy has not returned before the write end closes. After it closes, check the bytes and the completion signal. Requires Go 1.25 or later.

[Open the local TDD exercise](../practice/l5-17/README.md)

[adapted from the official example · testing/synctest · io.Copy](https://go.dev/blog/testing-time#example-iocopy) · [Golings · synctest1](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/synctest/synctest1/main_test.go)

<a id="l5-18"></a>

### L5-18 Sharing a sync.Pool across buffer sizes

Examine what happens when occasional large requests and frequent small ones reuse bytes.Buffer values. Define a separate policy for returning large buffers.

**Acceptance criteria**  Use bounded sizes and the same request sequence to compare both versions. Record benchmark or memory profile results. The test must allow the pool to discard cached items.

[Open the local TDD exercise](../practice/l5-18/README.md)

[Smallnest quiz · exercise 6](https://colobu.com/2019/04/28/go-concurrency-quizzes/#6-Pool) · [Go concurrency exercises · NewSizedBufferPool](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/16_sync_pool.go#L78)

<a id="l5-19"></a>

### L5-19 Partitioning CPU-bound work

GoPL 8.5 splits a Mandelbrot image into rows or regions for workers. Exercise 9.6 also varies GOMAXPROCS.

**Acceptance criteria**  Compare the sequential and parallel outputs pixel by pixel. Hold image size fixed, vary the worker count and GOMAXPROCS separately, and record timing and machine configuration.

[Open the local TDD exercise](../practice/l5-19/README.md)

[GoPL 8.5 · companion example](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch3/mandelbrot) · [GoPL 9.6 · companion example](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch3/mandelbrot)

<a id="l5-20"></a>

### L5-20 How long does a message take to cross N stages?

GoPL 9.4 asks you to build a goroutine pipeline of arbitrary length. Measure the time and resources needed to pass one value through every stage.

**Acceptance criteria**  Increase the number of stages within a predetermined memory budget. Record setup cost, delivery time for one value, and the state of the system after releasing the pipeline.

[Open the local TDD exercise](../practice/l5-20/README.md)

[GoPL 9.4 · companion example](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch8/pipeline3)

<a id="l5-21"></a>

### L5-21 Measuring throughput on two unbuffered channels

In GoPL 9.5, two endpoints exchange ping and pong repeatedly over two unbuffered channels. Write a repeatable benchmark.

**Acceptance criteria**  Fix the number of exchanges and specify how many communications make up a round trip. Report the time per round trip and the number of communications per second.

[Open the local TDD exercise](../practice/l5-21/README.md)

[GoPL 9.5 · companion example](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch8/pipeline1)

<a id="l5-22"></a>

### L5-22 Measuring the gains from parallel matrix multiplication

Compare sequential matrix multiplication with a row-parallel version, then use a WaitGroup to track when each row is complete.

**Acceptance criteria**  Use the same inputs and check every cell. Measure both small and larger matrices and explain the difference in the proportion of time spent starting workers and waiting for them.

[Open the local TDD exercise](../practice/l5-22/README.md)

[Cutajar 6.3 (parallel) · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter6/exercise6.3multi/matrixmultiplytime.go) · [Cutajar 6.3 (serial) · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter6/exercise6.3single/matrixmultiplytime.go) · [Cutajar 6.4 · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter6/exercise6.4/matrixmultiplywg.go)

<a id="l5-23"></a>

### L5-23 Acquiring multiple locks in a consistent order

Several requests each update a group of players' scores. The same players can appear in different requests, and requests can list them in different orders.

**Acceptance criteria**  Run concurrent updates for [A,B] and [B,A]. Explain the original deadlock condition. After the fix, both updates must take effect without a partial commit.

[Open the local TDD exercise](../practice/l5-23/README.md)

[Cutajar 11.1 · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter11/exercise11.1/scoreupdate.go)

<a id="l5-24"></a>

### L5-24 Diagnosing a shared countdown

A reader displays the seconds remaining while a background goroutine decrements the same variable. Find the missing synchronization between them.

**Acceptance criteria**  Drive the countdown with ticks under test control. Verify a valid sequence that eventually ends, then exercise both reads and decrements under the race detector.

[Open the local TDD exercise](../practice/l5-24/README.md)

[Cutajar 4.1 · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter4/exercise4.1/countdown.go)

<a id="l5-25"></a>

### L5-25 Finding a slow consumer with a block profile

Adapted from the official diagnostics documentation. Have several producers send messages to a slow consumer. Collect a block profile and find the call site with the most cumulative wait time.

**Acceptance criteria**  Compare two consumer speeds under the same workload. Record the affected functions and their wait samples. Explain how the cumulative wait time in a profile can exceed elapsed wall-clock time.

[Open the local TDD exercise](../practice/l5-25/README.md)

[adapted from the official example · Diagnostics · Profiling](https://go.dev/doc/diagnostics#profiling)

<a id="l5-26"></a>

### L5-26 Reconstructing a stall from an execution trace

Adapted from the Go execution tracing example. Trace a small worker pool and use a channel to pause and resume one task.

**Acceptance criteria**  Find the goroutine blocking and waking up in the trace. Identify the event that made it runnable and explain the stall from the event sequence.

[Open the local TDD exercise](../practice/l5-26/README.md)

[adapted from the official example · Diagnostics · Execution tracer](https://go.dev/doc/diagnostics#execution-tracer)

<a id="l5-27"></a>

### L5-27 Covering interleavings in a concurrent map test

Write a repeatable stress test with contention on the same key, parallel operations on different keys, and interleaved reads and writes. Keep a tally that you can check at the end.

**Acceptance criteria**  Run with -race. Check final values when the test establishes an order. When operations can occur in either order, assert only properties that must hold in both cases.

[Open the local TDD exercise](../practice/l5-27/README.md)

[Go concurrency exercises · TestConcurrentMapStress](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/21_testing_concurrency.go#L231)

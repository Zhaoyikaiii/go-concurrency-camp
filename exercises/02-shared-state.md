# L2 Shared state and synchronization

[Course overview](../README.md) · [Previous level](01-goroutines-and-channels.md) · [Next level](03-pipelines-and-workers.md) · [Source index](../SOURCES.md) · [Simplified Chinese](02-shared-state.zh-CN.md)

**Prerequisites**  Wait for a group of goroutines and explain who closes a channel.

**Completion criteria**  Choose how to protect shared data and explain when a check, update and reply take place.

**Start with these 4 exercises**  [Concurrent counter](#l2-01) → [Open, transact on and close a bank account](#l2-08) → [A closable FIFO queue](#l2-14) → [Give one goroutine ownership of an account](#l2-18)

## Protecting shared state

<a id="l2-01"></a>

### L2-01 Concurrent counter

Provide Inc and Value on a counter protected by a mutex and allow many goroutines to access it concurrently.

**Acceptance criteria**  Start 100 callers and have each increment 100 times. After all finish, the value is 10000 and the race detector passes.

[Open the local TDD exercise](../practice/l2-01/README.md)

[Learn Go with Tests · sync](https://github.com/quii/learn-go-with-tests/blob/592e9f747e9e851af40eb0a5cb0ac4fe86ef18a6/sync.md) · [Golings · concurrent2](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/concurrent/concurrent2/main_test.go) · [Golings · sync1](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/sync/sync1/main_test.go) · [Hugo Cruz · exercise 6](https://github.com/Hugo-cruz/golang-concurrency-exercises/blob/3f0ff5ee6de27a7f451af9975b655ca423cca4b2/README.md#L39)

<a id="l2-02"></a>

### L2-02 Accumulate with atomic operations

Implement concurrent addition and reads of one integer. Synchronize every access the same way.

**Acceptance criteria**  Have several callers add and subtract known values and verify the sum. Run -race with another caller continuously reading.

[Open the local TDD exercise](../practice/l2-02/README.md)

[Learnly · 04-sync/11-atomic](https://github.com/andcloudio/go-concurrency-exercises/blob/96592113a1f4a4c498e1efb60ddb2325d6ce2b3b/01-exercise/04-sync/11-atomic/main.go) · [Hugo Cruz · exercise 7](https://github.com/Hugo-cruz/golang-concurrency-exercises/blob/3f0ff5ee6de27a7f451af9975b655ca423cca4b2/README.md#L43) · [Golings · sync3](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/sync/sync3/main_test.go) · [Go concurrency exercises · NewAtomicCounter](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/07_atomic.go#L41)

<a id="l2-03"></a>

### L2-03 Maintain a monotonic maximum

Implement UpdateMax. Multiple writers submit candidates to one object and readers can retrieve the current maximum at any time.

**Acceptance criteria**  Submit 9, then concurrently submit 2, 15 and 12. The final value is 15. Successive values seen by any one reader never decrease.

[Open the local TDD exercise](../practice/l2-03/README.md)

[Go concurrency exercises · NewMaxTracker](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/07_atomic.go#L84)

<a id="l2-04"></a>

### L2-04 Count events and take independent snapshots

Count events by key. Snapshot returns a table of counts that the caller may modify.

**Acceptance criteria**  Update two keys while taking snapshots. Changing an old snapshot leaves internal counts intact. Final totals are accurate for each key.

[Open the local TDD exercise](../practice/l2-04/README.md)

[Go Concurrency Patterns · Stats](https://github.com/foadHoseyni/go-concurrency-patterns/blob/21c25244f544f2d5746cafbf840138fc78740ea1/syncx/ex1_stats.go)

<a id="l2-05"></a>

### L2-05 A read-mostly cache

Implement concurrent Get and Set for a key-value cache and define what the read and write locks protect.

**Acceptance criteria**  Several readers can read the same key. While writers replace its value, readers see only complete values that have been written.

[Open the local TDD exercise](../practice/l2-05/README.md)

[Go concurrency exercises · NewCache](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/05_mutex.go#L71) · [Golings · safety1](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/goroutine_safety/safety1/main_test.go)

<a id="l2-06"></a>

### L2-06 Use the zero value of sync.Map

Use sync.Map to store and retrieve keys written by several goroutines. Explain whether the original Chinese quiz program calling Len compiles.

**Acceptance criteria**  Cover missing keys, overwrites and reads after deletion. Explain the difference between Range and a consistent snapshot.

[Open the local TDD exercise](../practice/l2-06/README.md)

[Golings · safety2](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/goroutine_safety/safety2/main_test.go) · [Smallnest quiz · exercise 9](https://colobu.com/2019/04/28/go-concurrency-quizzes/#9-Map)

<a id="l2-07"></a>

### L2-07 Meter concurrent I/O

Wrap io.Reader and io.Writer to count bytes transferred and calls made for reads and writes separately. Implement the read statistics interface from the Go exercise.

**Acceptance criteria**  A short write returning n<len(p) adds only n bytes. Concurrent samples are consistent and reads are counted separately from writes.

[Open the local TDD exercise](../practice/l2-07/README.md)

[Exercism Go · paasio](https://github.com/exercism/go/tree/2f585bfb2d747b57b1031585de881d36902fd635/exercises/practice/paasio)

<a id="l2-08"></a>

### L2-08 Open, transact on and close a bank account

Share an account among several callers. Treat checking the balance and deducting a withdrawal as one operation and handle concurrent closure.

**Acceptance criteria**  Start with 100 and let two callers each withdraw 80. Only one can succeed. Access after closure reports failure as specified by the interface.

[Open the local TDD exercise](../practice/l2-08/README.md)

[Exercism Go · bank-account](https://github.com/exercism/go/tree/2f585bfb2d747b57b1031585de881d36902fd635/exercises/practice/bank-account)

<a id="l2-09"></a>

### L2-09 Transfer between accounts

Implement Transfer so that both account changes stay consistent. Run transfers from A to B and B to A concurrently.

**Acceptance criteria**  Insufficient funds leave both balances unchanged. Repeated transfers in opposite directions conserve the total balance and every call finishes.

[Open the local TDD exercise](../practice/l2-09/README.md)

[Go concurrency exercises · Transfer](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/05_mutex.go#L132)

## Initialization and condition waits

<a id="l2-10"></a>

### L2-10 Build a lookup table on first use

GoPL 9.2 asks you to initialize a PopCount lookup table lazily. Then cache a square-root table with OnceValue and compare the results returned to callers.

**Acceptance criteria**  The first concurrent queries build the table just once. Cover PopCount(0) and PopCount(255), and check the square-root entry for 1000.

[Open the local TDD exercise](../practice/l2-10/README.md)

[GoPL 9.2 · companion example](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch2/popcount) · [Learning Go, chapter 12, exercise 3](https://github.com/learning-go-book-2e/ch12/blob/08720ea422a3c0f0076ed6efc11147687f47163d/exercise_solutions/ex3/main.go)

<a id="l2-11"></a>

### L2-11 Remember initialization failures

Implement Lazy.Get so later calls reuse both the value and the error from the first load.

**Acceptance criteria**  Call it concurrently 100 times and check that the loader runs once. Try a loader that fails on its first call. All callers receive the same error.

[Open the local TDD exercise](../practice/l2-11/README.md)

[Go Concurrency Patterns · Lazy](https://github.com/foadHoseyni/go-concurrency-patterns/blob/21c25244f544f2d5746cafbf840138fc78740ea1/syncx/ex2_once.go) · [Golings · sync2](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/sync/sync2/main_test.go)

<a id="l2-12"></a>

### L2-12 Wait until a withdrawal is possible

A depositor adds 10 at a time and a withdrawing goroutine needs 50. Wait while funds are insufficient and recheck after waking.

**Acceptance criteria**  Starting at 0, the withdrawal is still pending after four deposits and completes after the fifth. The balance stays nonnegative when multiple withdrawers compete.

[Open the local TDD exercise](../practice/l2-12/README.md)

[Cutajar 5.1 · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter5/exercise5.1/stingyspendysignalon50.go)

<a id="l2-13"></a>

### L2-13 Wake all waiting readers

Several goroutines wait for configuration data. Use a condition variable to notify them of one update and handle readers that arrive later.

**Acceptance criteria**  Start three waiting readers before the update. All three receive the complete data after the update, and a later reader can proceed too.

[Open the local TDD exercise](../practice/l2-13/README.md)

[Learnly · 04-sync/22-cond](https://github.com/andcloudio/go-concurrency-exercises/blob/96592113a1f4a4c498e1efb60ddb2325d6ce2b3b/01-exercise/04-sync/22-cond/main.go)

<a id="l2-14"></a>

### L2-14 A closable FIFO queue

Implement Push, Pop and Close using sync.Cond. Pop waits on an empty queue. After closure, drain queued values before reporting the end.

**Acceptance criteria**  Close an empty queue while two readers are waiting. Both wake. Also test queued data, repeated closure and writes after closure.

[Open the local TDD exercise](../practice/l2-14/README.md)

[Go Concurrency Patterns · Queue](https://github.com/foadHoseyni/go-concurrency-patterns/blob/21c25244f544f2d5746cafbf840138fc78740ea1/syncx/ex8_cond.go)

<a id="l2-15"></a>

### L2-15 A bounded blocking queue

Implement enqueue, dequeue and size queries. Wait for space when full and for an element when empty. Recreate the platform's concurrent interface in Go.

**Acceptance criteria**  Use capacity one. Pause at the second enqueue, verify that it proceeds only after removing the first item and check FIFO order.

[Open the local TDD exercise](../practice/l2-15/README.md)

[LeetCode 1188 · Go port (premium problem)](https://leetcode.cn/problems/design-bounded-blocking-queue/) · [Semaphore puzzles · Producer-consumer with a finite buffer](https://allendowney.github.io/LittleBookOfSemaphores/sections/producer-consumer-with-a-finite-buffer.html) · [Go concurrency exercises · NewBoundedQueue](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/06_once_cond.go#L123)

<a id="l2-16"></a>

### L2-16 A one-shot barrier

Implement an N-party barrier. Each arriving participant waits until the entire group has arrived.

**Acceptance criteria**  N=1 proceeds immediately. For N=3, delay the third participant and ensure neither of the first two crosses early.

[Open the local TDD exercise](../practice/l2-16/README.md)

[Semaphore puzzles · Barrier](https://allendowney.github.io/LittleBookOfSemaphores/sections/barrier.html) · [Go concurrency exercises · NewBarrier](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/06_once_cond.go#L163)

<a id="l2-17"></a>

### L2-17 Check whether a task group is empty

Add TryWait to a custom wait group. Report whether all tasks have finished now while retaining a blocking Wait.

**Acceptance criteria**  TryWait is true initially, false after adding two tasks and after the first Done, and true after the final Done.

[Open the local TDD exercise](../practice/l2-17/README.md)

[Cutajar 6.2 · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter6/exercise6.2/waitgrptrywait.go)

## Expressing ownership through messages

<a id="l2-18"></a>

### L2-18 Give one goroutine ownership of an account

The bank in GoPL 9.1 keeps its balance in a dedicated goroutine. Extend Withdraw so concurrent callers each receive their own success or failure result.

**Acceptance criteria**  Submit different amounts concurrently and verify that each response reaches the right caller. A rejected withdrawal leaves the balance unchanged.

[Open the local TDD exercise](../practice/l2-18/README.md)

[GoPL 9.1 · companion example](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch9/bank1)

<a id="l2-19"></a>

### L2-19 Track remaining truck capacity

Implement Load, Free and Close for a fleet of trucks. Give one goroutine exclusive ownership of state and send it requests with reply addresses.

**Acceptance criteria**  Full and unknown trucks report errors according to the contract. Two Close calls both return. Queries after closure finish without waiting indefinitely.

[Open the local TDD exercise](../practice/l2-19/README.md)

[Go Concurrency Patterns · Tracker](https://github.com/foadHoseyni/go-concurrency-patterns/blob/21c25244f544f2d5746cafbf840138fc78740ea1/conc/ex8_actor.go)

<a id="l2-20"></a>

### L2-20 Pair dance partners from two queues

Pair leaders and followers from two waiting queues. Each person enters once and waits while no opposite role is available.

**Acceptance criteria**  Three leaders followed by two followers form exactly two pairs. Add the final follower and everyone leaves the waiting area.

[Open the local TDD exercise](../practice/l2-20/README.md)

[Semaphore puzzles · Queue](https://allendowney.github.io/LittleBookOfSemaphores/sections/queue.html)

<a id="l2-21"></a>

### L2-21 Print zero, odd and even numbers in turn

Assign zero, odd and even numbers to three goroutines that produce output only through their respective callbacks. Print a zero before every positive integer.

**Acceptance criteria**  For n=4 expect 01020304. Also check n=1, an odd upper bound and reversed startup order.

[Open the local TDD exercise](../practice/l2-21/README.md)

[LeetCode 1116 · Go port](https://leetcode.cn/problems/print-zero-even-odd/)

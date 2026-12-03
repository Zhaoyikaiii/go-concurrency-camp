# L4 Cancellation, timeouts, rate limiting and backpressure

[Course overview](../README.md) · [Previous level](03-pipelines-and-workers.md) · [Next level](05-debugging-and-measurement.md) · [Source index](../SOURCES.md) · [Simplified Chinese](04-cancellation-and-limits.zh-CN.md)

**Prerequisites**  Build a worker pool, merge multiple inputs and identify blocking sends and receives.

**Completion criteria**  Bound the number of operations in flight, their start rate and the total elapsed time independently. Account for every goroutine when the caller leaves early.

**Start with these 5 exercises**  [Cancel a blocked generator](#l4-03) → [Cancel a task group on its first error](#l4-14) → [Limit tasks in flight](#l4-18) → [Build a token bucket with burst capacity](#l4-21) → [Batch by size or elapsed time](#l4-25)

## Timeouts, cancellation and error propagation

<a id="l4-01"></a>

### L4-01 Set a deadline for receiving

Implement a receive with a timeout, then receive repeatedly until an absolute deadline.

**Acceptance criteria**  Test an immediately available value, a silent channel, and a continuous stream. Incoming values must never extend the deadline.

[Open the local TDD exercise](../practice/l4-01/README.md)

[Golings · select2](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/select/select2/main_test.go) · [Go concurrency exercises · ReceiveWithDeadline](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/03_select.go#L78) · [Cutajar 8.2 · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter8/exercise8.2/stopreadingafter.go)

<a id="l4-02"></a>

### L4-02 Time an entire command-line quiz

Read the questions and accept answers in order. Start the timer when the player confirms, and report the score when time runs out.

**Acceptance criteria**  Withhold the final answer using a controllable input source and check that the quiz still reports a score. Also finish all questions before time expires.

[Open the local TDD exercise](../practice/l4-02/README.md)

[Gophercises · Quiz Game, part 2](https://github.com/gophercises/quiz/blob/82fe91a9fa4711f2c3f751fd66b2b94fd8894d0e/README.md#part-2)

<a id="l4-03"></a>

### L4-03 Cancel a blocked generator

Return a stream from a generator and let the caller cancel after receiving enough values. Make both the generator and the squaring stage respect the context.

**Acceptance criteria**  Consume five items, stop reading, and cancel. Also try a downstream consumer that never reads. Both stages must signal their exit.

[Open the local TDD exercise](../practice/l4-03/README.md)

[Go Concurrency Patterns · Generate / Square](https://github.com/foadHoseyni/go-concurrency-patterns/blob/21c25244f544f2d5746cafbf840138fc78740ea1/conc/ex2_pipeline.go) · [Go Concurrency Quizzes · square](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Context-Aware%20Generator%20and%20Squarer%20Pipeline/README.md) · [Golings · context1](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/context/context1/main_test.go) · [Hugo Cruz · exercise 8](https://github.com/Hugo-cruz/golang-concurrency-exercises/blob/3f0ff5ee6de27a7f451af9975b655ca423cca4b2/README.md#L47)

<a id="l4-04"></a>

### L4-04 Build a cancellable relay

Implement orDone to forward arbitrary input to a caller. Respond to cancellation while waiting for either input or an output reader.

**Acceptance criteria**  Block the relay first on a receive and then on a send. In each case cancellation must close the output. When input ends normally, every received value reaches the output.

[Open the local TDD exercise](../practice/l4-04/README.md)

[Go Concurrency Quizzes · relay](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Channel%20Relay%20with%20Context%20Cancellation/README.md)

<a id="l4-05"></a>

### L4-05 Combine completion signals

Close a combined output when any input channel becomes readable or closes. Define what happens for zero or one input.

**Acceptance criteria**  Trigger only the last of ten inputs and check that the waiter wakes up. Internal waiters must exit even if the other inputs never fire.

[Open the local TDD exercise](../practice/l4-05/README.md)

[Go Concurrency Quizzes · or-channel](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/%3Cor%3E%20%E2%80%93%20Early%20Exit%20Channel%20from%20Many/README.md)

<a id="l4-06"></a>

### L4-06 Take n items from an infinite stream

Implement repeatFn and take. The former calls a function on demand and the latter delivers at most n items. The caller stops any remaining work.

**Acceptance criteria**  With n=0 the call ends immediately. With n=3 it yields exactly three items, and explicit cancellation stops the producer.

[Open the local TDD exercise](../practice/l4-06/README.md)

[Go Concurrency Quizzes · repeat](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/repeatFn%20and%20take%20with%20Context%20Cancellation/README.md)

<a id="l4-07"></a>

### L4-07 Shut down multiple producers

Have several producers write continuously to one channel. Broadcast cancellation, wait for each producer to clean up, and then close the output.

**Acceptance criteria**  Delay one producer's exit. The consumer must receive every delivered value, and the output must stay open until the last producer finishes cleanup.

[Open the local TDD exercise](../practice/l4-07/README.md)

[Go Concurrency Quizzes · shutdown](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Coordinated%20Producer%20Shutdown%20with%20Context%20and%20WaitGroup/README.md)

<a id="l4-08"></a>

### L4-08 Time out a function call

Wrap a function that takes no context in a call with a timeout. Explain how the underlying work ends if the caller returns first.

**Acceptance criteria**  Trigger the timeout before letting the function return. Check that the wrapper leaves no goroutine stuck delivering the result. Also test the function finishing first.

[Open the local TDD exercise](../practice/l4-08/README.md)

[Go Concurrency Patterns · WithTimeout](https://github.com/foadHoseyni/go-concurrency-patterns/blob/21c25244f544f2d5746cafbf840138fc78740ea1/conc/ex4_timeout.go) · [Go Concurrency Quizzes · timeout](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Running%20a%20Task%20with%20Context%20Timeout/README.md)

<a id="l4-09"></a>

### L4-09 Propagate request cancellation into storage

Write an HTTP handler backed by a slow store. Pass the request context to the store so it can abandon its work.

**Acceptance criteria**  Use a fake store to signal when it starts and stops. After client cancellation, observe the exit signal and check that the handler writes no stale response data.

[Open the local TDD exercise](../practice/l4-09/README.md)

[Learn Go with Tests · context](https://github.com/quii/learn-go-with-tests/blob/592e9f747e9e851af40eb0a5cb0ac4fe86ef18a6/context.md) · [Golings · context2](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/context/context2/main_test.go)

<a id="l4-10"></a>

### L4-10 Carry a request ID through a call chain

Use context to carry a request ID downstream and define the default when an ID is missing.

**Acceptance criteria**  Start two concurrent requests with different IDs and check that each log entry uses the correct one. Check the default when no ID is set.

[Open the local TDD exercise](../practice/l4-10/README.md)

[Golings · context3](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/context/context3/main_test.go) · [Go concurrency exercises · WithRequestID](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/10_context.go#L152)

<a id="l4-11"></a>

### L4-11 Stop a partitioned search on the first match

Divide an unsorted slice of integers among goroutines. Watch both the overall timeout and the signal that a match was found.

**Acceptance criteria**  Test a match in the last partition, duplicate matches, no match, and a deadline during the search. Verify that the other searchers exit when the call returns.

[Open the local TDD exercise](../practice/l4-11/README.md)

[interview-go · Q017](https://github.com/lifei6671/interview-go/blob/ac017e269c91983889f4dbd392c6318435f4239f/question/q017.md) · [Go concurrency exercises · SearchWithCancel](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/10_context.go#L59)

<a id="l4-12"></a>

### L4-12 Race mirror requests

Contact several mirrors concurrently, take the first result, and cancel the other requests. Also race two sites under a shared timeout.

**Acceptance criteria**  Use a local test server to block the slow site. After the fast site returns, the slow one observes cancellation. When both are slow, the call times out.

[Open the local TDD exercise](../practice/l4-12/README.md)

[GoPL 8.11 · companion example](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch1/fetchall) · [Learn Go with Tests · select](https://github.com/quii/learn-go-with-tests/blob/592e9f747e9e851af40eb0a5cb0ac4fe86ef18a6/select.md)

<a id="l4-13"></a>

### L4-13 Take the fastest replica in each search category

Split a search into categories with interchangeable replicas. Race the replicas within each category and collect results across categories.

**Acceptance criteria**  Stagger the winning replicas across categories. Each category contributes at most one result. Cancel before any replica returns and check for a context error in each category, then release the fake searches and observe their exits.

[Open the local TDD exercise](../practice/l4-13/README.md)

[Go Concurrency Quizzes · search](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Concurrent%20Search%20with%20Early%20Results%20and%20Context%20Cancellation/README.md)

<a id="l4-14"></a>

### L4-14 Cancel a task group on its first error

Run context-aware functions concurrently. Notify the group when a function fails, and wait for all tasks to exit before returning the first error.

**Acceptance criteria**  Have one task return a known error and another wait for cancellation and clean up. Cleanup must be complete when the caller receives the error.

[Open the local TDD exercise](../practice/l4-14/README.md)

[Go Concurrency Patterns · FirstError](https://github.com/foadHoseyni/go-concurrency-patterns/blob/21c25244f544f2d5746cafbf840138fc78740ea1/conc/ex5_firsterror.go) · [Go concurrency exercises · WithContext](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/17_errgroup.go#L73)

<a id="l4-15"></a>

### L4-15 Add a timeout to a WaitGroup wait

Wrap Wait to distinguish completion from timeout. Explain what happens to registered tasks after the wait times out.

**Acceptance criteria**  Finish the tasks before the timeout in one test and after it in another. In the latter case, release the tasks explicitly and verify that the helper waiter exits.

[Open the local TDD exercise](../practice/l4-15/README.md)

[interview-go · Q013](https://github.com/lifei6671/interview-go/blob/ac017e269c91983889f4dbd392c6318435f4239f/question/q013.md)

<a id="l4-16"></a>

### L4-16 Start or time out a game lobby

Start a game for everyone when enough players arrive. If the lobby times out first, release all waiting players.

**Acceptance criteria**  Test the last player arriving first and the deadline expiring first. Everyone in one game gets the same outcome, with a single decision even if arrival races the timeout.

[Open the local TDD exercise](../practice/l4-16/README.md)

[Cutajar 5.2 · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter5/exercise5.2/gamesynctimeout.go)

<a id="l4-17"></a>

### L4-17 Make a Reader cancellation-aware

Check a context before starting the next io.Reader.Read. Preserve the byte count and error from the underlying reader.

**Acceptance criteria**  Cancel between reads and check that the second call never reaches the underlying reader. Use a controllable blocking reader to explain whether an ongoing Read can be interrupted.

[Open the local TDD exercise](../practice/l4-17/README.md)

[Learn Go with Tests · context-aware-reader](https://github.com/quii/learn-go-with-tests/blob/592e9f747e9e851af40eb0a5cb0ac4fe86ef18a6/context-aware-reader.md)

## Rate limiting, backpressure and capacity

<a id="l4-18"></a>

### L4-18 Limit tasks in flight

Use a cancellable semaphore to cap concurrent downstream calls at K. Every task that acquires a permit returns it on completion.

**Acceptance criteria**  Fill all K slots with blocked tasks and cancel waiter K+1. Release one permit and verify that a new request can acquire it.

[Open the local TDD exercise](../practice/l4-18/README.md)

[Go Concurrency Patterns · Semaphore](https://github.com/foadHoseyni/go-concurrency-patterns/blob/21c25244f544f2d5746cafbf840138fc78740ea1/syncx/ex3_semaphore.go) · [Go Concurrency Quizzes · sema](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Concurrent%20Task%20Execution%20with%20Semaphore%20Limiting/README.md) · [Semaphore puzzles · Multiplex](https://allendowney.github.io/LittleBookOfSemaphores/sections/multiplex.html)

<a id="l4-19"></a>

### L4-19 Allocate permits by task weight

Let small and large tasks request different numbers of permits at once. Implement grouped acquisition and release.

**Acceptance criteria**  With capacity 5, acquire 3 and request 3 more. The second request waits and acquires the whole amount once enough permits are freed. Total holdings never exceed 5.

[Open the local TDD exercise](../practice/l4-19/README.md)

[Cutajar 5.3 · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter5/exercise5.3/weightedsemaphore.go) · [Go concurrency exercises · NewWeightedSemaphore](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/12_semaphore.go#L146)

<a id="l4-20"></a>

### L4-20 Limit crawler start frequency

Following loong's exercise, start at most one fetch per second. Earlier slow requests may still be running.

**Acceptance criteria**  Record start times with a fake fetcher. Make a fetch last more than one interval and check that later requests can still start on schedule.

[Open the local TDD exercise](../practice/l4-20/README.md)

[loong · 0-limit-crawler](https://github.com/loong/go-concurrency-exercises/blob/39c1ab9b02c0cc21bd66ea1e31335c4bf4dd6708/0-limit-crawler/README.md)

<a id="l4-21"></a>

### L4-21 Build a token bucket with burst capacity

Implement Wait on a bucket that starts full and refills at fixed intervals until it reaches capacity.

**Acceptance criteria**  With capacity 3, allow three calls immediately. A fourth waits for a refill. Cancelling a waiter must not permanently consume a permit.

[Open the local TDD exercise](../practice/l4-21/README.md)

[Go Concurrency Patterns · Limiter](https://github.com/foadHoseyni/go-concurrency-patterns/blob/21c25244f544f2d5746cafbf840138fc78740ea1/syncx/ex5_ratelimit.go) · [Go concurrency exercises · NewTokenBucket](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/11_rate_limiting.go#L74)

<a id="l4-22"></a>

### L4-22 Rate-limit by key

Give each client an independent quota. In the IP-address variant, one IP may succeed only once in a three-minute window.

**Acceptance criteria**  Have 100 different keys each make competing requests. Each key succeeds once during the window and can succeed again in the next window.

[Open the local TDD exercise](../practice/l4-22/README.md)

[interview-go · Q011](https://github.com/lifei6671/interview-go/blob/ac017e269c91983889f4dbd392c6318435f4239f/question/q011.md) · [Go concurrency exercises · NewPerKeyLimiter](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/11_rate_limiting.go#L141)

<a id="l4-23"></a>

### L4-23 Handle overload with a leaky bucket

Implement a bounded queue that drains at a fixed rate. Define its capacity and the return value for an overflowing burst.

**Acceptance criteria**  Pause draining and fill the queue. The next submission must fail as specified. Resume draining and check that slots open at the configured rate.

[Open the local TDD exercise](../practice/l4-23/README.md)

[Go concurrency exercises · NewLeakyBucket](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/11_rate_limiting.go#L170)

<a id="l4-24"></a>

### L4-24 Offer blocking and nonblocking buffer writes

Give one FIFO buffer Put(ctx), TryPut, and Get(ctx). On a full buffer, Put waits and TryPut rejects immediately.

**Acceptance criteria**  Set capacity to 1. Cancel a second Put while it waits and verify that the original value remains. After removing it, the next TryPut succeeds.

[Open the local TDD exercise](../practice/l4-24/README.md)

[Go Concurrency Patterns · Buffer](https://github.com/foadHoseyni/go-concurrency-patterns/blob/21c25244f544f2d5746cafbf840138fc78740ea1/syncx/ex9_backpressure.go)

<a id="l4-25"></a>

### L4-25 Batch by size or elapsed time

Send a batch as soon as it reaches size. Start the timer with its first item and flush a partial batch when time runs out.

**Acceptance criteria**  Test a full batch, a single-item timeout, flushing the tail when input closes, and sending nothing while idle. Each batch must have independent data.

[Open the local TDD exercise](../practice/l4-25/README.md)

[Go Concurrency Patterns · Batch](https://github.com/foadHoseyni/go-concurrency-patterns/blob/21c25244f544f2d5746cafbf840138fc78740ea1/conc/ex7_batch.go)

<a id="l4-26"></a>

### L4-26 Share a processing budget across a user's requests

First limit a free operation to ten seconds. Then give each free user ten seconds shared across requests, charging the sum of actual processing times. Handle paid users separately.

**Acceptance criteria**  With a controllable clock, spend six seconds on the first request and allow only four for the second. Concurrent requests for one user must not spend the same balance twice.

[Open the local TDD exercise](../practice/l4-26/README.md)

[loong · 3-limit-service-time](https://github.com/loong/go-concurrency-exercises/blob/39c1ab9b02c0cc21bd66ea1e31335c4bf4dd6708/3-limit-service-time/README.md)

<a id="l4-27"></a>

### L4-27 Collect the first 100 odd numbers

Use a fixed number of workers to generate candidates continuously. When the main goroutine has received 100 odd numbers, tell all workers to stop.

**Acceptance criteria**  Return exactly 100 odd values. Have one worker try to deliver the 101st item and verify that it can still exit.

[Open the local TDD exercise](../practice/l4-27/README.md)

[Ardan Labs · channels 4](https://github.com/ardanlabs/gotraining/blob/b906d60a4f9174d4953f258c849fa8e881a142e6/topics/go/concurrency/channels/exercises/template4/template4.go)

<a id="l4-28"></a>

### L4-28 Bound concurrency and collect every error

Use maxParallel to cap the number of functions running at once. Keep every failure and return an aggregate error after all submitted work finishes.

**Acceptance criteria**  With a limit of 2, fail the first and last tasks. Peak concurrency is at most 2, the successful tasks between them still run, and both errors can be identified.

[Open the local TDD exercise](../practice/l4-28/README.md)

[Go Concurrency Quizzes · bounded](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Controlled%20Parallel%20Execution%20with%20Error%20Aggregation/README.md)

<a id="l4-29"></a>

### L4-29 Retry tasks within individual limits

Run tasks concurrently with a retry limit for each one and record each final error. Respond to context cancellation during waits and before resubmission.

**Acceptance criteria**  Use one task that fails once and then succeeds, plus one that always fails. Check the attempt counts and start no new attempts after cancellation.

[Open the local TDD exercise](../practice/l4-29/README.md)

[Go concurrency exercises · RunWithRetry](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/17_errgroup.go#L253)

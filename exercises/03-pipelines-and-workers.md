# L3 Pipelines, fan-in, fan-out and worker pools

[Course overview](../README.md) · [Previous level](02-shared-state.md) · [Next level](04-cancellation-and-limits.md) · [Source index](../SOURCES.md) · [Simplified Chinese](03-pipelines-and-workers.zh-CN.md)

**Prerequisites**  Deliver results safely over channels and understand mutual exclusion and shared state.

**Completion criteria**  Distribute tasks among workers, handle empty input and out-of-order completion, and deliver complete results after every stage finishes.

**Start with these 5 exercises**  [Count letter frequencies in parallel](#l3-06) → [An integer pipeline](#l3-07) → [Merge multiple inputs into one output](#l3-09) → [Build a fixed-size worker pool](#l3-11) → [Crawl a cyclic link graph](#l3-18)

## Splitting work, merging results and preserving order

<a id="l3-01"></a>

### L3-01 Check websites concurrently

Change the serial CheckWebsites implementation to call an injected check function concurrently and return a map from URL to availability.

**Acceptance criteria**  Write a fake checker that makes one site wait for another check to start. The final map includes both possible statuses.

[Open the local TDD exercise](../practice/l3-01/README.md)

[Learn Go with Tests · concurrency](https://github.com/quii/learn-go-with-tests/blob/592e9f747e9e851af40eb0a5cb0ac4fe86ef18a6/concurrency.md) · [Go concurrency exercises · FetchAll](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/04_waitgroup.go#L53)

<a id="l3-02"></a>

### L3-02 Collect results by input position

Call fetch concurrently for each ID and return results in their original positions, including repeated IDs.

**Acceptance criteria**  For input A, B, A, make B finish first. Results still correspond to A, B, A. Empty input also returns.

[Open the local TDD exercise](../practice/l3-02/README.md)

[Go Concurrency Patterns · FetchAll](https://github.com/foadHoseyni/go-concurrency-patterns/blob/21c25244f544f2d5746cafbf840138fc78740ea1/conc/ex1_fetchall.go) · [Cutajar 7.3 · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter7/exercise7.3/collectresults.go)

<a id="l3-03"></a>

### L3-03 Overlap production and consumption

Split serial message retrieval and processing into stages so the consumer can start while the producer fetches the next message.

**Acceptance criteria**  Pause the second fetch and verify that the first message has begun processing. Resume and account for every message exactly once.

[Open the local TDD exercise](../practice/l3-03/README.md)

[loong · 1-producer-consumer](https://github.com/loong/go-concurrency-exercises/blob/39c1ab9b02c0cc21bd66ea1e31335c4bf4dd6708/1-producer-consumer/README.md) · [Semaphore puzzles · Producer-consumer problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/producer-consumer-problem.html)

<a id="l3-04"></a>

### L3-04 Read files and search text in parallel

First implement cat for multiple files. Add keyword search over a file list, one directory and a recursive directory tree. Use temporary directories for input.

**Acceptance criteria**  Include a matching top-level file, a matching nested file and an empty file. Report every matching path once. All reads have finished at return.

[Open the local TDD exercise](../practice/l3-04/README.md)

[Cutajar 2.1 · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter2/exercise2.1/catfiles.go) · [Cutajar 2.2 · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter2/exercise2.2/grepfiles.go) · [Cutajar 2.3 · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter2/exercise2.3/grepdir.go) · [Cutajar 2.4 · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter2/exercise2.4/grepdirrec.go)

<a id="l3-05"></a>

### L3-05 Find filenames and return paths in stable order

Traverse directories in parallel, match filenames and sort the output after every subdirectory finishes.

**Acceptance criteria**  Place files with the same name in two directories and a third file matching only by content. Return just the two paths in the same order on every run.

[Open the local TDD exercise](../practice/l3-05/README.md)

[Cutajar 6.1 · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter6/exercise6.1/orderedfilesearch.go)

<a id="l3-06"></a>

### L3-06 Count letter frequencies in parallel

Split several texts among goroutines and combine their frequency counts. Follow the Go exercise's treatment of Unicode, case and nonletters.

**Acceptance criteria**  Handle an empty list and empty strings. Compare against a serial count for input containing ø, φ and 本. Run the original benchmark.

[Open the local TDD exercise](../practice/l3-06/README.md)

[Exercism Go · parallel-letter-frequency](https://github.com/exercism/go/tree/2f585bfb2d747b57b1031585de881d36902fd635/exercises/practice/parallel-letter-frequency) · [Cutajar 3.1 · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter3/exercise3.1/wordfrequency.go) · [Cutajar 4.4 · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter4/exercise4.4/wordfrequencymutex.go)

<a id="l3-07"></a>

### L3-07 An integer pipeline

Connect generation, transformation and reduction stages. Start with a sum of squares, then introduce filtering before mapping.

**Acceptance criteria**  With inputs 1, 2 and 3, the sum of squares is 14. Filtering for even inputs reduces it to 4. Empty input produces 0.

[Open the local TDD exercise](../practice/l3-07/README.md)

[Learnly · 02-pipeline/01-pipeline](https://github.com/andcloudio/go-concurrency-exercises/blob/96592113a1f4a4c498e1efb60ddb2325d6ce2b3b/02-exercise/02-pipeline/01-pipeline/main.go) · [Go concurrency exercises · Filter](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/02_pipeline.go#L92) · [Golings · concpat3](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/concurrency_patterns/concpat3/main_test.go)

<a id="l3-08"></a>

### L3-08 Chain n transformation stages

Implement inc so each stage reads an input stream and adds one to every value. The caller chooses the number of stages.

**Acceptance criteria**  Send 0 through five stages to get 5. Zero stages preserve the original value. Multiple inputs retain their count and the output closes normally.

[Open the local TDD exercise](../practice/l3-08/README.md)

[Go Concurrency Quizzes · inc](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Channel%20Chaining%20with%20inc/README.md)

<a id="l3-09"></a>

### L3-09 Merge multiple inputs into one output

Implement Merge to forward messages from any number of input channels to one output. Close the output after every input ends.

**Acceptance criteria**  Close one empty input early and keep two other inputs flowing. Check the multiset including duplicates, and test zero inputs.

[Open the local TDD exercise](../practice/l3-09/README.md)

[Go Concurrency Patterns · Merge](https://github.com/foadHoseyni/go-concurrency-patterns/blob/21c25244f544f2d5746cafbf840138fc78740ea1/conc/ex6_merge.go) · [Go Concurrency Quizzes · merge](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Merging%20Channels%20Concurrently/README.md) · [Golings · concpat2](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/concurrency_patterns/concpat2/main_test.go) · [Hugo Cruz · exercise 3](https://github.com/Hugo-cruz/golang-concurrency-exercises/blob/3f0ff5ee6de27a7f451af9975b655ca423cca4b2/README.md#L27)

<a id="l3-10"></a>

### L3-10 Fan out to consumers of different speeds

Distribute one stream among several outputs. Try round-robin distribution and distribution to whichever consumer is ready.

**Acceptance criteria**  For round robin, check the sequence on each output. For ready-based dispatch, pause one consumer and check that the others still get work.

[Open the local TDD exercise](../practice/l3-10/README.md)

[Go concurrency exercises · FanOut](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/09_fan_out_fan_in.go#L34) · [Go concurrency exercises · FanOutFirstAvailable](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/09_fan_out_fan_in.go#L45)

<a id="l3-11"></a>

### L3-11 Build a fixed-size worker pool

Start only W worker goroutines. Have them take jobs from one queue and finish after collecting every result. Extend this to deliver results in submission order.

**Acceptance criteria**  Block W jobs at a gate. Job W+1 must not have started. Release the gate and verify each input was processed once. For ordered results, check every position.

[Open the local TDD exercise](../practice/l3-11/README.md)

[Go Concurrency Patterns · Pool](https://github.com/foadHoseyni/go-concurrency-patterns/blob/21c25244f544f2d5746cafbf840138fc78740ea1/conc/ex3_pool.go) · [Go Concurrency Quizzes · pool](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Worker%20Pool%20with%20Goroutines%20and%20Channels/README.md) · [Go concurrency exercises · NewWorkerPool](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/08_worker_pool.go#L54) · [Golings · concpat1](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/concurrency_patterns/concpat1/main_test.go) · [Hugo Cruz · exercise 4](https://github.com/Hugo-cruz/golang-concurrency-exercises/blob/3f0ff5ee6de27a7f451af9975b655ca423cca4b2/README.md#L31)

<a id="l3-12"></a>

### L3-12 Compute in parallel batches

Divide the input into fixed-size batches. Process a batch in parallel and wait for it to finish before starting the next.

**Acceptance criteria**  Use five items and batches of two. Pause the last item of the first batch. The second batch cannot start. Release it and verify the single item in the final batch also completes.

[Open the local TDD exercise](../practice/l3-12/README.md)

[Go concurrency exercises · ProcessBatches](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/04_waitgroup.go#L71)

<a id="l3-13"></a>

### L3-13 Collect every task failure

Run a group of potentially failing downloads concurrently. First wait for all and return any one error, then implement collection of every error.

**Acceptance criteria**  Use three fake downloaders to produce two different errors. errors.Is should match each one in the aggregate. Return nil when all succeed.

[Open the local TDD exercise](../practice/l3-13/README.md)

[Go Concurrency Quizzes · downloads](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Concurrent%20Downloads%20with%20Error%20Aggregation/README.md) · [Go Concurrency Quizzes · anyerror](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Concurrent%20Function%20Execution%20with%20Error%20Propagation/README.md) · [Go concurrency exercises · AllErrors](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/04_waitgroup.go#L117)

<a id="l3-14"></a>

### L3-14 A stream of values and errors

Have a generation stage produce values or item-level errors. Downstream, sum the values and count failed items separately.

**Acceptance criteria**  Inject a failure at fixed intervals. Verify the sum and failure count item by item. Successful values after an error still contribute.

[Open the local TDD exercise](../practice/l3-14/README.md)

[Go concurrency exercises · GenerateWithError](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/02_pipeline.go#L141)

<a id="l3-15"></a>

### L3-15 Sort four partitions and merge

Divide integers into four partitions, sort each in a separate goroutine and merge into one sorted result.

**Acceptance criteria**  Preserve duplicates, negative values and every item when the length is not divisible by four. Compare element by element with a serial sort of a copy.

[Open the local TDD exercise](../practice/l3-15/README.md)

[UCI · Module 3](https://www.coursera.org/learn/golang-concurrency)

<a id="l3-16"></a>

### L3-16 Four roles print FizzBuzz

Assign one goroutine each to ordinary integers, multiples of 3, multiples of 5 and multiples of both. Produce one ordered sequence together.

**Acceptance criteria**  Input 16 gives exactly 16 entries. The fifteenth appears once and reads fizzbuzz. All four roles can exit after running.

[Open the local TDD exercise](../practice/l3-16/README.md)

[LeetCode 1195 · Go port](https://leetcode.cn/problems/fizz-buzz-multithreaded/) · [Smallnest workshop · Go example](https://github.com/smallnest/dive-to-gosync-workshop/blob/1980cede07ea857df8a1845a08291f16deafbf53/7.orchestration/fizzbuzz1/fizzbuzz.go)

<a id="l3-17"></a>

### L3-17 A wall of clocks across time zones

In GoPL 8.1, clockwall reads several clock servers concurrently and updates a distinct display position for each region.

**Acceptance criteria**  Simulate three time zones on three local ports. Pause one server. The other two keep updating and every reading remains associated with its region.

[Open the local TDD exercise](../practice/l3-17/README.md)

[GoPL 8.1 · companion example](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch8/clock2)

<a id="l3-18"></a>

### L3-18 Crawl a cyclic link graph

Traverse the Tour's fake Fetcher concurrently and fetch each URL at most once. Then implement GoPL 8.6's maximum hop count, counting the start as depth 0.

**Acceptance criteria**  Include a self-loop, a node reachable along two paths and a junction of a long and a short path. Verify request counts and the set of nodes reachable within the depth limit.

[Open the local TDD exercise](../practice/l3-18/README.md)

[Go Tour · Web Crawler](https://go.dev/tour/concurrency/10) · [GoPL 8.6 · companion example](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch8/crawl2)

## Stream structure and consumer speed

<a id="l3-19"></a>

### L3-19 Merge two sorted streams

Merge two ascending channels into one ascending stream. When one input ends, emit the tail of the other.

**Acceptance criteria**  Inputs [1,4,4] and [2,4,9] produce [1,2,4,4,4,9]. Also test with data on only one side.

[Open the local TDD exercise](../practice/l3-19/README.md)

[Go Concurrency Quizzes · sorted](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Merging%20Two%20Sorted%20Channels/README.md)

<a id="l3-20"></a>

### L3-20 Duplicate a stream

Implement tee so every input appears on both outputs. Support different reader speeds and context cancellation.

**Acceptance criteria**  Fast and slow readers eventually receive the same sequence. Cancel while one reader is paused and check that the forwarding goroutine exits.

[Open the local TDD exercise](../practice/l3-20/README.md)

[Go Concurrency Quizzes · tee](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Duplicating%20a%20Stream%20with%20tee/README.md)

<a id="l3-21"></a>

### L3-21 Flatten a channel of channels

Implement bridge to forward each inner stream in arrival order to a single output.

**Acceptance criteria**  Feed [1,2], an empty stream and [3] to obtain [1,2,3]. Cancellation finishes the operation while waiting on either the outer or an inner stream.

[Open the local TDD exercise](../practice/l3-21/README.md)

[Go Concurrency Quizzes · bridge](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Flattening%20Streams%20of%20Streams%20with%20bridge/README.md)

<a id="l3-22"></a>

### L3-22 Display only the latest temperature

Connect a high-frequency sensor to a low-frequency display. When the display is ready, deliver the most recently received sample. Intermediate readings may be skipped.

**Acceptance criteria**  Have the relay receive 10, 11 and 12 before releasing the display. It shows 12. Follow the specified behavior when no new sample is available.

[Open the local TDD exercise](../practice/l3-22/README.md)

[Cutajar 8.1 · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter8/exercise8.1/latesttemp.go)

<a id="l3-23"></a>

### L3-23 Keep the latest N values in a ring buffer

Implement write, read and close. On overflow, a new write overwrites the oldest unread value. Allow remaining values to be read after closing.

**Acceptance criteria**  With capacity three, write 1 through 5 and close. Read 3, 4 and 5 in order, then report the end.

[Open the local TDD exercise](../practice/l3-23/README.md)

[Go Concurrency Quizzes · ring](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Ring%20Buffer%20with%20Overwriting%20Writes/README.md)

<a id="l3-24"></a>

### L3-24 Disable an input when its player leaves

Monitor action streams for four players. Closing a stream removes that player. End the round when only one player remains.

**Acceptance criteria**  Have three players leave in different orders. Record one departure per player and verify that one player remains when the round ends.

[Open the local TDD exercise](../practice/l3-24/README.md)

[Cutajar 8.3 · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter8/exercise8.3/twoormore.go)

<a id="l3-25"></a>

### L3-25 Log values as they pass through

Write a Print stage that logs and forwards each element, retaining its original type. Add a terminal Drain that only consumes to the end.

**Acceptance criteria**  Use a recording writer to compare the order of input, log entries and output. The terminal stage returns when input closes or cancellation occurs.

[Open the local TDD exercise](../practice/l3-25/README.md)

[Cutajar 9.3 · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter9/exercise9.3/printchannel.go) · [Cutajar 9.4 · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter9/exercise9.4/drain.go)

<a id="l3-26"></a>

### L3-26 Generate squares up to a threshold

Implement a squares generator and a predicate-based TakeUntil. Connect logging, consumption and the stop signal into one pipeline.

**Acceptance criteria**  For a threshold of 100, include 100 and exclude the next square. Each stage has an observable exit event at the end.

[Open the local TDD exercise](../practice/l3-26/README.md)

[Cutajar 9.1 · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter9/exercise9.1/generatesquares.go) · [Cutajar 9.2 · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter9/exercise9.2/takeuntil.go) · [Cutajar 9.5 · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter9/exercise9.5/squaresuntil.go)

<a id="l3-27"></a>

### L3-27 Map in parallel and reduce

Distribute input among N workers to apply a map operation. Use the supplied reduction function to accumulate a single result from an initial value.

**Acceptance criteria**  Squaring 1 through 4 and summing yields 30. Test with one worker, four workers and empty input.

[Open the local TDD exercise](../practice/l3-27/README.md)

[Go concurrency exercises · MapReduce](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/09_fan_out_fan_in.go#L153)

<a id="l3-28"></a>

### L3-28 Read the first m lines across sorted files

Each io.Reader provides sorted lines. Read concurrently to obtain the first m lines in global lexicographic order.

**Acceptance criteria**  Include an empty file, duplicate lines and fewer than m lines in total. The result equals the prefix of a full sort. Once enough lines are collected, every reader can finish.

[Open the local TDD exercise](../practice/l3-28/README.md)

[Go Concurrency Quizzes · head](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Concurrent%20Sorted%20Head%20from%20Multiple%20Readers/README.md)

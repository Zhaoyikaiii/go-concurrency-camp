# L7 Projects and distributed systems labs

[Course overview](../README.md) · [Previous level](06-synchronization-puzzles.md) · [Source index](../SOURCES.md) · [Simplified Chinese](07-projects-and-labs.zh-CN.md)

**Prerequisites**  Combine pipelines, timeouts and synchronization. Drive tests with a fake clock, a fake backend or a local service. For the MIT labs, know the basics of RPC and distributed systems.

**Completion criteria**  Handle concurrency, errors and shutdown across real interfaces. In multi-node labs, maintain correct results through retries, disconnects and restarts.

**Start with these 5 exercises**  [Handle slow subscribers](#l7-04) → [A file digest tree with bounded concurrency](#l7-08) → [Compute a key once for overlapping calls](#l7-15) → [Drain a task processor before a deadline](#l7-18) → [Distribute MapReduce tasks across processes](#l7-23)

## Combining I/O, state and shutdown

<a id="l7-01"></a>

### L7-01 Half-close an echo connection

In GoPL 8.3 the client closes the TCP write side at end of standard input and keeps reading. In 8.4 the server waits for the echo tasks it dispatched before closing its own write side.

**Acceptance criteria**  Have the client send two lines and immediately half-close. It must still receive every echo for both lines, followed by EOF.

[Open the local TDD exercise](../practice/l7-01/README.md)

[GoPL 8.3 · companion example](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch8/netcat3) · [GoPL 8.4 · companion example](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch8/reverb2)

<a id="l7-02"></a>

### L7-02 A concurrent file server

GoPL 8.2 asks for a concurrent FTP server that can change directories, list files, and transfer files. Use temporary local directories to explore per-session state.

**Acceptance criteria**  Have two clients enter different directories and concurrently upload or fetch files with the same name. Each must see its own directory's contents. Closing one session must leave the other working.

[Open the local TDD exercise](../practice/l7-02/README.md)

[GoPL 8.2 · companion example](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch8/clock2)

<a id="l7-03"></a>

### L7-03 Chat room membership and nicknames

Add a membership roster and login nicknames to the chat server. Handle arrivals, messages, departures, and repeated queries.

**Acceptance criteria**  Have A enter before B. B must receive the current roster. Messages must carry the correct nickname, and after A leaves, later rosters must omit A.

[Open the local TDD exercise](../practice/l7-03/README.md)

[GoPL 8.12 · companion example](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch8/chat) · [GoPL 8.14 · companion example](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch8/chat)

<a id="l7-04"></a>

### L7-04 Handle slow subscribers

Implement broadcast, subscription, and unsubscription. A slow client may miss a message while fast clients continue to receive broadcasts.

**Acceptance criteria**  Stop one reader and verify that a fast reader still receives later messages. Publish and unsubscribe concurrently, checking that nothing sends on a closed channel.

[Open the local TDD exercise](../practice/l7-04/README.md)

[Go Concurrency Patterns · Broker](https://github.com/foadHoseyni/go-concurrency-patterns/blob/21c25244f544f2d5746cafbf840138fc78740ea1/syncx/ex6_broker.go) · [GoPL 8.15 · companion example](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch8/chat)

<a id="l7-05"></a>

### L7-05 Clean up idle connections

First disconnect an echo client after ten seconds without input. Then give each chat client its own idle timer.

**Acceptance criteria**  Keep A silent while B keeps speaking. When A expires, B remains online. A message from A before expiry must reset A's own timer.

[Open the local TDD exercise](../practice/l7-05/README.md)

[GoPL 8.8 · companion example](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch8/reverb2) · [GoPL 8.13 · companion example](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch8/chat)

<a id="l7-06"></a>

### L7-06 A cancellable same-host crawler and offline mirror

Extend a deduplicated traversal to restrict the host, rewrite internal links, and make HTTP requests cancellable. Build a graph using a local test site and a fake parser.

**Acceptance criteria**  Cover cycles, duplicate edges, cross-host links, and blocking requests. The resulting mirror must support offline navigation, and in-flight requests must receive cancellation.

[Open the local TDD exercise](../practice/l7-06/README.md)

[GoPL 8.7 · companion example](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch8/crawl2) · [GoPL 8.10 · companion example](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch8/crawl2) · [LeetCode 1242 · Go port (premium problem)](https://leetcode.cn/problems/web-crawler-multithreaded/)

<a id="l7-07"></a>

### L7-07 Report disk usage separately for each root

GoPL 8.9 asks you to traverse several starting directories at once and periodically display each root's own total.

**Acceptance criteria**  Seed temporary directories with files of different sizes. Block a subdirectory and check that other roots still make progress. Each final total must match a sequential scan.

[Open the local TDD exercise](../practice/l7-07/README.md)

[GoPL 8.9 · companion example](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch8/du3)

<a id="l7-08"></a>

### L7-08 A file digest tree with bounded concurrency

Split traversal, hashing, and result collection into a pipeline. Limit the number of active hashers and allow the whole pipeline to shut down on error.

**Acceptance criteria**  An empty directory yields an empty map. Compare each path's digest to a sequential run. Inject a repeatable read error and check both the returned error and worker termination.

[Open the local TDD exercise](../practice/l7-08/README.md)

[adapted from the official example · Pipelines · bounded parallelism](https://go.dev/blog/pipelines#bounded-parallelism)

<a id="l7-09"></a>

### L7-09 A stable fingerprint for a directory

Hash the files in parallel, then combine their digests in a deterministic file order to obtain a single directory digest.

**Acceptance criteria**  Make the last file finish first. The result must still match the sequential version. Define and return a result for the empty directory too.

[Open the local TDD exercise](../practice/l7-09/README.md)

[Cutajar 10.1 · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter10/exercise10.1/dirhashconcurrent.go)

<a id="l7-10"></a>

### L7-10 Pipeline a sequential image processor

Split the course's sequential image processor into read, transform, and write stages so different images can occupy different stages at once.

**Acceptance criteria**  Prepare two small images with known pixels. Check the output pixel by pixel, then simulate a downstream stage stopping early and verify that upstream releases the resources it opened.

[Open the local TDD exercise](../practice/l7-10/README.md)

[Learnly · 02-pipeline/04-image-processing-sequential](https://github.com/andcloudio/go-concurrency-exercises/blob/96592113a1f4a4c498e1efb60ddb2325d6ce2b3b/02-exercise/02-pipeline/04-image-processing-sequential/main.go)

<a id="l7-11"></a>

### L7-11 Count lines across a set of documents

Replace the textbook's sequential reads with concurrent reads. Sum the newline counts across responses and handle failures.

**Acceptance criteria**  Use a local HTTP test server to return an empty document, a multiline document, and an error status. On successful inputs the count must match a sequential run and all response bodies must close.

[Open the local TDD exercise](../practice/l7-11/README.md)

[Cutajar 10.3 · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter10/exercise10.3/totallines.go)

<a id="l7-12"></a>

### L7-12 Fetch ranked news and cache the results

Fetch story details concurrently, filter out entries unsuitable for display, and collect the first N suitable stories in ranking order. Refresh the results page when its cache expires.

**Acceptance criteria**  Make lower-ranked stories finish first and mix several invalid entries into the leading ranks. The result must still contain the first N valid stories. Cache hits must avoid upstream requests.

[Open the local TDD exercise](../practice/l7-12/README.md)

[Gophercises · Quiet HN](https://github.com/gophercises/quiet_hn/blob/a46a1fecf2b80e1b0064c398714e06ac82a847de/README.md#concurrency)

<a id="l7-13"></a>

### L7-13 Expire concurrent sessions

Have request handlers update last activity while a background task periodically removes inactive sessions. Use the original exercise's activity and cleanup deadlines.

**Acceptance criteria**  Keep renewed sessions alive. In the original exercise, a session silent for over five seconds should disappear by about the seventh second. Overlap a sweep with renewal and run -race.

[Open the local TDD exercise](../practice/l7-13/README.md)

[loong · 5-session-cleaner](https://github.com/loong/go-concurrency-exercises/blob/39c1ab9b02c0cc21bd66ea1e31335c4bf4dd6708/5-session-cleaner/README.md)

<a id="l7-14"></a>

### L7-14 Repair a concurrent LRU cache

Protect the cache index, eviction order, and slow database lookup path so concurrent hits and evictions update state correctly.

**Acceptance criteria**  Use a small capacity to create a predictable eviction sequence, then run the original tests and -race. Also measure runtime with the simulated slow database.

[Open the local TDD exercise](../practice/l7-14/README.md)

[loong · 2-race-in-cache](https://github.com/loong/go-concurrency-exercises/blob/39c1ab9b02c0cc21bd66ea1e31335c4bf4dd6708/2-race-in-cache/README.md)

<a id="l7-15"></a>

### L7-15 Compute a key once for overlapping calls

Let simultaneous queries for the same key share one computation's value or error. Then try the cancellable memoization variant in GoPL 9.3 and decide which results may stay in the cache.

**Acceptance criteria**  Overlapping calls for the same key invoke the underlying function once. Different keys can start together. In the basic version, a later request recomputes the value. In the cached version, a canceled computation leaves no result.

[Open the local TDD exercise](../practice/l7-15/README.md)

[Go Concurrency Patterns · Group](https://github.com/foadHoseyni/go-concurrency-patterns/blob/21c25244f544f2d5746cafbf840138fc78740ea1/syncx/ex4_singleflight.go) · [Go concurrency exercises · NewSingleFlight](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/18_singleflight.go#L53) · [GoPL 9.3 · companion example](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch9/memo5)

<a id="l7-16"></a>

### L7-16 Batch requests for different keys over a short window

Build a request batcher that sends keys arriving during a short window to a batch backend and returns each key's result to its original callers.

**Acceptance criteria**  Use a barrier to submit A, B, and A together. Check the backend batch, identical-key replies, and routing for different keys. A lone caller must also receive a reply after the window expires.

[Open the local TDD exercise](../practice/l7-16/README.md)

[Go concurrency exercises · NewRequestCoalescer](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/18_singleflight.go#L207)

<a id="l7-17"></a>

### L7-17 An overloaded HTTP work queue

Bound the admission queue and use a fixed worker count to handle connections. Return a busy response when the queue fills.

**Acceptance criteria**  Occupy all workers and queue slots, then send another request and check for HTTP 503. Once earlier tasks are released, new requests should receive normal service again.

[Open the local TDD exercise](../practice/l7-17/README.md)

[Cutajar 10.2 · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter10/exercise10.2/httpservernonblocking.go)

<a id="l7-18"></a>

### L7-18 Drain a task processor before a deadline

Allow Submit and Shutdown to run concurrently. On shutdown, stop accepting work, drain admitted tasks, and cancel handlers still running when the deadline expires.

**Acceptance criteria**  Hold one task in progress. Test a normal drain, cancellation at the deadline, and submissions during shutdown. Account for every accepted task.

[Open the local TDD exercise](../practice/l7-18/README.md)

[Go Concurrency Patterns · Processor](https://github.com/foadHoseyni/go-concurrency-patterns/blob/21c25244f544f2d5746cafbf840138fc78740ea1/syncx/ex7_shutdown.go)

<a id="l7-19"></a>

### L7-19 Handle the first and second interrupt

Handle SIGINT in a program with a background process. The first interrupt asks it to stop gracefully. A second interrupt forces immediate termination if it is still running.

**Acceptance criteria**  Test in a subprocess or with injected signals. One interrupt must let cleanup finish. Two must interrupt deliberately stalled cleanup.

[Open the local TDD exercise](../practice/l7-19/README.md)

[loong · 4-graceful-sigint](https://github.com/loong/go-concurrency-exercises/blob/39c1ab9b02c0cc21bd66ea1e31335c4bf4dd6708/4-graceful-sigint/README.md)

<a id="l7-20"></a>

### L7-20 Multiple robots in one room

Complete steps 2 and 3 of the Exercism Go exercise. Run the room and robots separately and use channels to report moves, collisions, logs, and final positions.

**Acceptance criteria**  One robot must stay within the walls and two robots cannot occupy one square. Report final positions after the script ends. Cover duplicate names and invalid actions.

[Open the local TDD exercise](../practice/l7-20/README.md)

[Exercism Go · robot-simulator](https://github.com/exercism/go/tree/2f585bfb2d747b57b1031585de881d36902fd635/exercises/practice/robot-simulator)

<a id="l7-21"></a>

### L7-21 A bidirectional directory walker

One goroutine expands directories and emits paths. Another reads file information and sends newly discovered directories back. Design a protocol that makes progress even when both sides have items to send.

**Acceptance criteria**  Build a directory tree that produces pending sends on both sides at once. Output each file exactly once and have both ends exit when all directories have been processed.

[Open the local TDD exercise](../practice/l7-21/README.md)

[Cutajar 11.2 · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter11/exercise11.2/allfilesinfoselect.go)

<a id="l7-22"></a>

### L7-22 Borrow and return connections concurrently

Manage reusable connections up to a limit. Support waiting to borrow, returning a connection, and closing the pool. Simulate connections with an injected factory to avoid requiring a database.

**Acceptance criteria**  When the pool is exhausted, another borrow must wait or exit through its context. A return lets a waiter proceed. New requests after closure must get an error, and active connections must stay within the limit.

[Open the local TDD exercise](../practice/l7-22/README.md)

[Go concurrency exercises · NewDBPool](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/20_real_world.go#L117) · [Go concurrency exercises · NewConnectionPool](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/12_semaphore.go#L191)

## Testing multi-node concurrency with lab test suites

<a id="l7-23"></a>

### L7-23 Distribute MapReduce tasks across processes

Complete MIT 6.5840 Lab 1. Have the coordinator handle concurrent worker requests, completion reports, and task reassignment.

**Acceptance criteria**  Run the course's word count and index tests. Stop a worker mid-task and verify that the task can be reassigned and that the final output is correct.

[Open the local TDD exercise](../practice/l7-23/README.md)

[MIT 6.5840 · Lab 1](https://pdos.csail.mit.edu/6.824/labs/lab-mr.html)

<a id="l7-24"></a>

### L7-24 A versioned key-value store and distributed lock

Complete Lab 2. Use version numbers to decide whether concurrent Put operations can succeed. Then use Clerk.Get and Clerk.Put to implement mutual exclusion between clients.

**Acceptance criteria**  Cover two clients racing for the same version, lost messages, and retries. Distinguish version conflicts from uncertain outcomes according to the course specification, and pass the lock and KV tests.

[Open the local TDD exercise](../practice/l7-24/README.md)

[MIT 6.5840 · Lab 2](https://pdos.csail.mit.edu/6.824/labs/lab-kvsrv1.html)

<a id="l7-25"></a>

### L7-25 Raft elections and replication

Complete Labs 3A and 3B. Handle heartbeats, votes, and log replication across nodes concurrently, while delivering committed entries to the application in order.

**Acceptance criteria**  Each term has at most one leader. Disconnect and reconnect nodes and verify that commits can continue. Run the course's 3A and 3B tests.

[Open the local TDD exercise](../practice/l7-25/README.md)

[MIT 6.5840 · Lab 3](https://pdos.csail.mit.edu/6.824/labs/lab-raft1.html)

<a id="l7-26"></a>

### L7-26 Raft restarts and snapshots

Continue with Labs 3C and 3D. Recover the necessary state after restart, compact history with snapshots, and allow lagging nodes to catch up.

**Acceptance criteria**  Run the 3C and 3D tests with repeated restarts, log compaction, and lagging nodes rejoining. Verify that committed state stays consistent.

[Open the local TDD exercise](../practice/l7-26/README.md)

[MIT 6.5840 · Lab 3](https://pdos.csail.mit.edu/6.824/labs/lab-raft1.html)

<a id="l7-27"></a>

### L7-27 A fault-tolerant key-value service

Complete Labs 4A–4C. Connect client requests to Raft commits, state-machine application, and replies to callers. Then introduce snapshots.

**Acceptance criteria**  Pass the course's linearizability tests with concurrent clients and leader changes. Enable snapshots and verify recovery after restarting.

[Open the local TDD exercise](../practice/l7-27/README.md)

[MIT 6.5840 · Lab 4](https://pdos.csail.mit.edu/6.824/labs/lab-kvraft1.html)

<a id="l7-28"></a>

### L7-28 Migrate shards while serving requests

Complete Labs 5A–5C. Migrate shards while serving requests, support recovery after a controller is interrupted, and allow controllers to compete to change configurations.

**Acceptance criteria**  Keep reads and writes running during migration. Cover requests with an old configuration, controller failure, and simultaneous actions from two controllers. Run the tests for each part of the lab.

[Open the local TDD exercise](../practice/l7-28/README.md)

[MIT 6.5840 · Lab 5](https://pdos.csail.mit.edu/6.824/labs/lab-shard1.html)

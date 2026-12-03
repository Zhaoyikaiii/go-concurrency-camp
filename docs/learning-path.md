# Learning path and exercise guide

English · [Simplified Chinese](learning-path.zh-CN.md)

## Learning path

| Level | Exercises | Prerequisites | What you will practice |
| --- | ---: | --- | --- |
| [L1 Goroutines and channels](../exercises/01-goroutines-and-channels.md) | 20 | Go functions, loops, and slices | Pass values, signal completion, and predict how buffered, closed, and nil channels behave. |
| [L2 Shared state and synchronization](../exercises/02-shared-state.md) | 21 | Sending, receiving, and waiting in L1 | Protect shared state across transfers, initialization, queues, and wakeups. |
| [L3 Pipelines, fan-in, fan-out, and worker pools](../exercises/03-pipelines-and-workers.md) | 28 | L1–L2 | Split and combine work, bound worker counts, and maintain order when results arrive out of sequence. |
| [L4 Cancellation, timeouts, limits, and backpressure](../exercises/04-cancellation-and-limits.md) | 29 | Ability to write an L3 worker pool | Handle early exits, error propagation, rate limits, concurrent work, and backpressure. |
| [L5 Races, deadlocks, leaks, and performance](../exercises/05-debugging-and-measurement.md) | 27 | Experience implementing L1–L4 | Explain behavior using wait relationships, race reports, virtual time, benchmarks, and traces. |
| [L6 Synchronization puzzles and primitives](../exercises/06-synchronization-puzzles.md) | 28 | L2 primitives and L5 interleaving analysis | Implement protocols for multiple roles and reason about exclusion, progress, and bounded waiting. |
| [L7 Projects and distributed systems labs](../exercises/07-projects-and-labs.md) | 28 | L3–L5, plus basic RPC for the distributed labs | Handle cancellation, overload, retries, and consistency in services, caches, crawlers, and clusters. |

## Fourteen exercises to start with

Try two exercises at each level. The first introduces a mechanism and the second puts it in a more demanding setting. Work down the rows and revisit the corresponding level for extra practice.

| Goal | First exercise | Second exercise |
| --- | --- | --- |
| Pass values and finish cleanly | [Return a sum over a channel](../exercises/01-goroutines-and-channels.md#l1-02) | [Two producers, one output](../exercises/01-goroutines-and-channels.md#l1-15) |
| Protect one value, then a transaction | [Concurrent counter](../exercises/02-shared-state.md#l2-01) | [Transfer between two accounts](../exercises/02-shared-state.md#l2-09) |
| Build a pipeline and bound its concurrency | [Integer pipeline](../exercises/03-pipelines-and-workers.md#l3-07) | [Fixed-size worker pool](../exercises/03-pipelines-and-workers.md#l3-11) |
| Exit while waiting | [Cancel a blocked generator](../exercises/04-cancellation-and-limits.md#l4-03) | [Limit tasks in flight](../exercises/04-cancellation-and-limits.md#l4-18) |
| Explain and verify blocking | [A wait group and a full queue](../exercises/05-debugging-and-measurement.md#l5-07) | [Verify that a goroutine is still waiting](../exercises/05-debugging-and-measurement.md#l5-17) |
| Synchronize rounds and roles | [Reusable barrier](../exercises/06-synchronization-puzzles.md#l6-01) | [Build a water molecule](../exercises/06-synchronization-puzzles.md#l6-11) |
| Handle errors and shutdown end to end | [Bounded parallel file digests](../exercises/07-projects-and-labs.md#l7-08) | [Drain a worker service before a deadline](../exercises/07-projects-and-labs.md#l7-18) |

## Browse by topic

| Topic | Exercises |
| --- | --- |
| Channel closure and lifecycle | [L1-05](../exercises/01-goroutines-and-channels.md#l1-05) · [L1-15](../exercises/01-goroutines-and-channels.md#l1-15) · [L3-09](../exercises/03-pipelines-and-workers.md#l3-09) · [L4-07](../exercises/04-cancellation-and-limits.md#l4-07) |
| Ordering, backpressure, and dropping items | [L3-02](../exercises/03-pipelines-and-workers.md#l3-02) · [L3-20](../exercises/03-pipelines-and-workers.md#l3-20) · [L3-23](../exercises/03-pipelines-and-workers.md#l3-23) · [L4-24](../exercises/04-cancellation-and-limits.md#l4-24) · [L7-04](../exercises/07-projects-and-labs.md#l7-04) |
| Mutex, Cond, Once, and atomic | [L2-01](../exercises/02-shared-state.md#l2-01) · [L2-10](../exercises/02-shared-state.md#l2-10) · [L2-14](../exercises/02-shared-state.md#l2-14) · [L5-12](../exercises/05-debugging-and-measurement.md#l5-12) · [L5-14](../exercises/05-debugging-and-measurement.md#l5-14) |
| Context, errgroup, and early returns | [L4-08](../exercises/04-cancellation-and-limits.md#l4-08) · [L4-09](../exercises/04-cancellation-and-limits.md#l4-09) · [L4-12](../exercises/04-cancellation-and-limits.md#l4-12) · [L4-14](../exercises/04-cancellation-and-limits.md#l4-14) · [L4-29](../exercises/04-cancellation-and-limits.md#l4-29) |
| Semaphores, rate limits, and batching | [L4-18](../exercises/04-cancellation-and-limits.md#l4-18) · [L4-19](../exercises/04-cancellation-and-limits.md#l4-19) · [L4-20](../exercises/04-cancellation-and-limits.md#l4-20) · [L4-21](../exercises/04-cancellation-and-limits.md#l4-21) · [L4-25](../exercises/04-cancellation-and-limits.md#l4-25) |
| Singleflight, caching, and coalescing requests | [L7-12](../exercises/07-projects-and-labs.md#l7-12) · [L7-14](../exercises/07-projects-and-labs.md#l7-14) · [L7-15](../exercises/07-projects-and-labs.md#l7-15) · [L7-16](../exercises/07-projects-and-labs.md#l7-16) |
| Data races, deadlocks, and goroutine leaks | [L5-04](../exercises/05-debugging-and-measurement.md#l5-04) · [L5-07](../exercises/05-debugging-and-measurement.md#l5-07) · [L5-08](../exercises/05-debugging-and-measurement.md#l5-08) · [L5-11](../exercises/05-debugging-and-measurement.md#l5-11) · [L5-15](../exercises/05-debugging-and-measurement.md#l5-15) |
| Virtual time, performance, and tracing | [L5-16](../exercises/05-debugging-and-measurement.md#l5-16) · [L5-17](../exercises/05-debugging-and-measurement.md#l5-17) · [L5-19](../exercises/05-debugging-and-measurement.md#l5-19) · [L5-25](../exercises/05-debugging-and-measurement.md#l5-25) · [L5-26](../exercises/05-debugging-and-measurement.md#l5-26) |
| Classic synchronization and interview problems | [L1-09](../exercises/01-goroutines-and-channels.md#l1-09) · [L2-21](../exercises/02-shared-state.md#l2-21) · [L3-16](../exercises/03-pipelines-and-workers.md#l3-16) · [L6-10](../exercises/06-synchronization-puzzles.md#l6-10) · [L6-11](../exercises/06-synchronization-puzzles.md#l6-11) · [L6-25](../exercises/06-synchronization-puzzles.md#l6-25) |
| MapReduce, Raft, and sharding | [L7-23](../exercises/07-projects-and-labs.md#l7-23) · [L7-24](../exercises/07-projects-and-labs.md#l7-24) · [L7-25](../exercises/07-projects-and-labs.md#l7-25) · [L7-26](../exercises/07-projects-and-labs.md#l7-26) · [L7-27](../exercises/07-projects-and-labs.md#l7-27) · [L7-28](../exercises/07-projects-and-labs.md#l7-28) |

The MIT exercises at the end of L7 use task leases, voting, snapshots, and request deduplication as local milestones. Follow the course links on each exercise for the full multi-node project requirements.

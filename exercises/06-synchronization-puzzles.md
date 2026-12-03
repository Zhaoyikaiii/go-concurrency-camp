# L6 Synchronization puzzles and primitives

[Course overview](../README.md) · [Previous level](05-debugging-and-measurement.md) · [Next level](07-projects-and-labs.md) · [Source index](../SOURCES.md) · [Simplified Chinese](06-synchronization-puzzles.zh-CN.md)

**Prerequisites**  Work with Mutex, Cond, channels and atomic operations. Distinguish mutual exclusion, deadlock and starvation.

**Completion criteria**  Verify capacity, ordering and mutual exclusion using event traces. State your scheduling assumptions and explain how waiters make progress.

**Start with these 5 exercises**  [A reusable barrier](#l6-01) → [Dining philosophers](#l6-10) → [Assemble a water molecule](#l6-11) → [Four passengers cross a river](#l6-17) → [Close a bus queue when the bus arrives](#l6-25)

## From one synchronization round to reusable protocols

<a id="l6-01"></a>

### L6-01 A reusable barrier

Have a fixed group of N participants repeat a task over several rounds. Before starting the next stage, each participant must wait for everyone to finish the current round.

**Acceptance criteria**  Record arrivals and releases over 50 rounds. A participant that reaches the next round early must not use a signal from the previous round to finish it early.

[Open the local TDD exercise](../practice/l6-01/README.md)

[Semaphore puzzles · Reusable barrier](https://allendowney.github.io/LittleBookOfSemaphores/sections/reusable-barrier.html)

<a id="l6-02"></a>

### L6-02 A reader-writer lock with nonblocking acquisition

Extend a reader-writer lock of your own with TryWriteLock and TryReadLock. Both methods must return immediately.

**Acceptance criteria**  While a read lock is held, another read lock must succeed and a write attempt must fail. While a write lock is held, both attempts must fail. After release, either can succeed.

[Open the local TDD exercise](../practice/l6-02/README.md)

[Cutajar 4.2 · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter4/exercise4.2/readtrywritemutex.go) · [Cutajar 4.3 · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter4/exercise4.3/tryreadwritemutex.go)

<a id="l6-03"></a>

### L6-03 Run a function once using only channels

Implement Do(f) for concurrent callers, with channels as the only synchronization primitive. Consider what a new caller sees while f is still running.

**Acceptance criteria**  Block the first f on a test signal. Concurrent callers must wait until it finishes. Under heavy concurrency, the execution count must be one.

[Open the local TDD exercise](../practice/l6-03/README.md)

[Go Concurrency Quizzes · channel once](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Channel-Based%20Implementation%20of%20%3Conce%3E/README.md)

<a id="l6-04"></a>

### L6-04 Wait for a task group using only channels

Implement a single-use Group with the given interface for registering tasks, calling Done, and waiting. Define how the last task synchronizes with waiting callers.

**Acceptance criteria**  Register three tasks. Wait must still block after two finish and return once the third finishes. An empty group must also complete.

[Open the local TDD exercise](../practice/l6-04/README.md)

[Go Concurrency Quizzes · group](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Custom%20WaitGroup%20with%20Channel%20Synchronization/README.md)

<a id="l6-05"></a>

### L6-05 Model a channel with condition variables

Implement Send and Receive with a lock, condition variables, and a queue. A positive capacity allows buffering. At zero capacity the sender must hand the value to a receiver.

**Acceptance criteria**  With capacity two, the third send must wait for space. At zero capacity, a sender that arrives first must wait for a matching receiver. Check the order of the messages received.

[Open the local TDD exercise](../practice/l6-05/README.md)

[Cutajar 7.4 · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter7/exercise7.4/channelcondvar.go)

<a id="l6-06"></a>

### L6-06 Readers and writers share a room

Design a protocol that allows several readers to read together and gives writers exclusive access. Then try to give a queued writer a turn even when readers keep arriving.

**Acceptance criteria**  Use an event log to check every exclusion rule. Explain why a writer eventually gets in under a continuous stream of readers, and state the scheduling assumptions you need.

[Open the local TDD exercise](../practice/l6-06/README.md)

[Semaphore puzzles · Readers-writers problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/readers-writers-problem.html)

<a id="l6-07"></a>

### L6-07 A mutual-exclusion gate with bounded waiting

Using the book's assumptions about semaphores, design mutual exclusion with bounded waiting. Argue separately that at most one participant is inside and that each waiter eventually gets a turn.

**Acceptance criteria**  For finitely many participants, state the scheduling assumptions and give a bound on waiting. Have one goroutine repeatedly request reentry and check that the other waiters make progress.

[Open the local TDD exercise](../practice/l6-07/README.md)

[Semaphore puzzles · No-starve mutex](https://allendowney.github.io/LittleBookOfSemaphores/sections/no-starve-mutex.html)

<a id="l6-08"></a>

### L6-08 Build a spinlock and TryLock with atomics

Implement Lock and Unlock with an atomic boolean, then add TryLock, which makes only one attempt.

**Acceptance criteria**  Under contention, at most one caller may be in the critical section. TryLock must fail promptly while the lock is held and succeed after release.

[Open the local TDD exercise](../practice/l6-08/README.md)

[Cutajar 12.1 · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter12/exercise12.1/spinlockbool.go) · [Cutajar 12.2 · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter12/exercise12.2/spinlockbooltry.go)

<a id="l6-09"></a>

### L6-09 Extend a spinlock into a counting semaphore

Use an atomic counter to coordinate callers competing for several permits. Acquisition must never drive the available count below zero.

**Acceptance criteria**  Set the capacity to two and make a third caller wait. It must be able to acquire a permit after the first two release theirs. Use events to verify peak usage and the final available count.

[Open the local TDD exercise](../practice/l6-09/README.md)

[Cutajar 12.3 · companion code](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter12/exercise12.3/spinsemaphore.go)

## Sharing resources among different roles

<a id="l6-10"></a>

### L6-10 Dining philosophers

Each of five goroutines needs both its left and right forks to eat. Coordinate picking up the forks, eating, and putting them back.

**Acceptance criteria**  Record the owner of each fork. Each fork has at most one owner, all five philosophers finish the requested number of rounds, and you can explain how the protocol prevents circular wait.

[Open the local TDD exercise](../practice/l6-10/README.md)

[LeetCode 1226 · Go port](https://leetcode.cn/problems/the-dining-philosophers/) · [UCI · Module 4](https://www.coursera.org/learn/golang-concurrency) · [Semaphore puzzles · Dining philosophers](https://allendowney.github.io/LittleBookOfSemaphores/sections/dining-philosophers.html) · [Smallnest workshop · Go example](https://github.com/smallnest/dive-to-gosync-workshop/blob/1980cede07ea857df8a1845a08291f16deafbf53/11.classical_problems/dining_philosophers_problem1/main.go)

<a id="l6-11"></a>

### L6-11 Assemble a water molecule

Two kinds of goroutines run hydrogen and oxygen callbacks. Each group of three callbacks must form exactly one water molecule.

**Acceptance criteria**  Shuffle the arrival order of enough H and O atoms. Each successive group of three outputs must contain two H and one O, in any order within the group.

[Open the local TDD exercise](../practice/l6-11/README.md)

[LeetCode 1117 · Go port](https://leetcode.cn/problems/building-h2o/) · [Semaphore puzzles · Building H₂O](https://allendowney.github.io/LittleBookOfSemaphores/sections/building-ho.html) · [Smallnest workshop · Go example](https://github.com/smallnest/dive-to-gosync-workshop/blob/1980cede07ea857df8a1845a08291f16deafbf53/7.orchestration/water/water_test.go)

<a id="l6-12"></a>

### L6-12 Match pairs of ingredients

In each round the supplier puts out two different ingredients. Only the participant who lacks those two ingredients may consume them. In the extension, the supplier can keep adding to the inventory.

**Acceptance criteria**  In the round-based version, wake only the correct participant each time. In the accumulating version, reconcile the quantities supplied, left over, and consumed for each ingredient.

[Open the local TDD exercise](../practice/l6-12/README.md)

[Semaphore puzzles · Cigarette smokers problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/cigarette-smokers-problem.html) · [Semaphore puzzles · Generalized Smokers Problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/generalized-smokers-problem.html)

<a id="l6-13"></a>

### L6-13 Call the cook once for an empty pot

Several diners each take a serving from a common pot. When the pot is empty, ask the cook once to replenish it with M servings.

**Acceptance criteria**  Have several diners encounter the empty pot at the same time. Each refill must trigger only one request. The total consumed plus the remainder must match the supply.

[Open the local TDD exercise](../practice/l6-13/README.md)

[Semaphore puzzles · The dining savages problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/the-dining-savages-problem.html)

<a id="l6-14"></a>

### L6-14 The sleeping barber

Model one barber, a limited waiting area, and arriving customers. Customers may leave when the shop is full. Then require service in arrival order.

**Acceptance criteria**  The barber waits in an empty shop and the first customer can wake the barber. Check who enters, leaves without service, and finishes. In the FIFO version also check service order.

[Open the local TDD exercise](../practice/l6-14/README.md)

[Semaphore puzzles · The barbershop problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/the-barbershop-problem.html) · [Semaphore puzzles · The FIFO barbershop](https://allendowney.github.io/LittleBookOfSemaphores/sections/the-fifo-barbershop.html)

<a id="l6-15"></a>

### L6-15 Multiple barbers, a sofa, and a cash register

Model Hilzer's barbershop with three barber chairs, four sofa seats, and a single checkout. Customers progress from standing to the sofa, a haircut, and payment.

**Acceptance criteria**  No more than 20 people may be in the shop. Respect the capacity of each area and the queue order at the sofa and in the standing area. Process at most one payment at a time.

[Open the local TDD exercise](../practice/l6-15/README.md)

[Semaphore puzzles · Hilzer's Barbershop problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/hilzers-barbershop-problem.html)

<a id="l6-16"></a>

### L6-16 Santa, the reindeer, and the elves

Wake the coordinator when nine reindeer are ready or three elves form a group. When both conditions hold, apply the priority specified in the original puzzle.

**Acceptance criteria**  Make both requests ready, then verify that the reindeer are served first. While the current three elves are still being helped, the next group stays in the waiting area.

[Open the local TDD exercise](../practice/l6-16/README.md)

[Semaphore puzzles · The Santa Claus problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/the-santa-claus-problem.html)

<a id="l6-17"></a>

### L6-17 Four passengers cross a river

Two kinds of passengers share a four-seat boat. Each boat can carry four of one kind or two of each. Select a captain and wait until everyone in the group has boarded before rowing.

**Acceptance criteria**  Record each boat's composition and departure. No boat has a 3+1 split, each departs exactly once, and boarding events for successive boats never interleave.

[Open the local TDD exercise](../practice/l6-17/README.md)

[Semaphore puzzles · River crossing problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/river-crossing-problem.html)

<a id="l6-18"></a>

### L6-18 From one roller-coaster car to several

Start with a car of capacity C. Dispatch it only when full and load it again only after everyone gets off. Then allow several cars on the track at once.

**Acceptance criteria**  The single car carries exactly C passengers per trip. Multiple cars may run simultaneously. Only one loads at a time, and cars finish unloading in loading order.

[Open the local TDD exercise](../practice/l6-18/README.md)

[Semaphore puzzles · The roller coaster problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/the-roller-coaster-problem.html) · [Semaphore puzzles · Multi-car Roller Coaster problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/multi-car-roller-coaster-problem.html)

<a id="l6-19"></a>

### L6-19 Concurrent searches, insertions, and deletions

On a linked list, allow several searchers to coexist with a single inserter. A deleter needs exclusive access.

**Acceptance criteria**  Test every pair of roles. Check that permitted overlaps actually occur and that no other role is active during deletion. Run -race on accesses to the list.

[Open the local TDD exercise](../practice/l6-19/README.md)

[Semaphore puzzles · The search-insert-delete problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/the-search-insert-delete-problem.html)

<a id="l6-20"></a>

### L6-20 Groups share a passage with limited capacity

Model a bathroom with capacity three that only one group may use at a time. Add a policy to prevent starvation when the other group keeps waiting. Also try a two-way rope bridge with capacity five.

**Acceptance criteria**  Use events to check capacity and group membership. Keep feeding requests from the current direction and explain when admission stops and when the direction changes.

[Open the local TDD exercise](../practice/l6-20/README.md)

[Semaphore puzzles · The unisex bathroom problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/the-unisex-bathroom-problem.html) · [Semaphore puzzles · No-starve unisex bathroom problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/no-starve-unisex-bathroom-problem.html) · [Semaphore puzzles · Baboon crossing problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/baboon-crossing-problem.html)

<a id="l6-21"></a>

### L6-21 Give passage to the majority

Two groups share a path that several members of one group can use together. When the waiting side becomes the majority, close admission for the current side, drain the path, and hand it over.

**Acceptance criteria**  Arrange for the waiting group to overtake the current group. Record when admission stops, when the last occupant leaves, and when the other group gets permission.

[Open the local TDD exercise](../practice/l6-21/README.md)

[Semaphore puzzles · The Modus Hall Problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/the-modus-hall-problem.html)

<a id="l6-22"></a>

### L6-22 A full sushi bar waits for the whole table to leave

Fill vacancies while fewer than five people are seated. Once the table fills, wait for everyone at that table to leave before seating the next group.

**Acceptance criteria**  After a full table loses four diners, a newcomer must still wait. Once the fifth leaves, admit diners up to the number of vacancies. At most five may sit at once.

[Open the local TDD exercise](../practice/l6-22/README.md)

[Semaphore puzzles · The sushi bar problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/the-sushi-bar-problem.html)

<a id="l6-23"></a>

### L6-23 Dynamic staffing ratios at a childcare center

Adults and children enter and leave independently. Always keep the number of children at or below three times the number of adults.

**Acceptance criteria**  Check the remaining capacity when two adults try to leave together. Admitting an adult must allow a previously blocked child to enter.

[Open the local TDD exercise](../practice/l6-23/README.md)

[Semaphore puzzles · The child care problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/the-child-care-problem.html)

<a id="l6-24"></a>

### L6-24 A room under inspection

Coordinate students and a dean. The dean may enter an empty room or one with over 50 students. While inside, the dean blocks new students and cannot leave until the students have left.

**Acceptance criteria**  Cover zero, 50, and 51 students. During an evacuation the original students may leave, and no new student may enter while the dean is present.

[Open the local TDD exercise](../practice/l6-24/README.md)

[Semaphore puzzles · The room party problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/the-room-party-problem.html)

<a id="l6-25"></a>

### L6-25 Close a bus queue when the bus arrives

A bus carries at most 50 people. Only passengers waiting at arrival may board. Anyone arriving after boarding starts must wait for the next bus.

**Acceptance criteria**  An empty stop lets the bus depart immediately. With 51 early passengers and one late arrival, the first bus takes at most 50 and leaves the late arrival behind.

[Open the local TDD exercise](../practice/l6-25/README.md)

[Semaphore puzzles · The Senate Bus problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/the-senate-bus-problem.html)

<a id="l6-26"></a>

### L6-26 A certificate ceremony in stages

Model applicants, spectators, and a judge. Restrict entry while the judge is present. Confirmation must wait until the applicants inside have checked in, and certificates may be collected only after confirmation.

**Acceptance criteria**  Record entry, check-in, confirmation, certificate collection, and exit. With the judge present, verify applicants and spectators have the respective exit permissions specified by the puzzle.

[Open the local TDD exercise](../practice/l6-26/README.md)

[Semaphore puzzles · The Faneuil Hall problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/the-faneuil-hall-problem.html)

<a id="l6-27"></a>

### L6-27 The last diner at the table

A departing diner must avoid leaving someone who is still eating alone. In the extension, diners also coordinate taking their seats after collecting food.

**Acceptance criteria**  Test two diners finishing one after the other, and a diner collecting food before anyone else. Check the rule against sitting alone both during the meal and when taking a seat.

[Open the local TDD exercise](../practice/l6-27/README.md)

[Semaphore puzzles · Dining Hall problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/dining-hall-problem.html) · [Semaphore puzzles · Extended Dining Hall problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/extended-dining-hall-problem.html)

<a id="l6-28"></a>

### L6-28 A traffic-light intersection

Two roads share an intersection. The light starts green for road one. Use callbacks to change the light and let cars pass. Switch the light only when necessary.

**Acceptance criteria**  Arrange cars from the same road and from alternating roads. Consecutive cars on one road need no extra light changes, and cars from different roads must never cross together.

[Open the local TDD exercise](../practice/l6-28/README.md)

[LeetCode 1279 · Go port (premium problem)](https://leetcode.cn/problems/traffic-light-controlled-intersection/)

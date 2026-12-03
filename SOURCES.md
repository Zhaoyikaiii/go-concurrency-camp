# Sources and coverage

English · [Simplified Chinese](SOURCES.zh-CN.md)

[Learning path](docs/learning-path.md)

The inventory was reviewed on 2026-12-03 and organized into 25 collections, courses, or publications. Each exercise can draw on several sources. Follow the exercise IDs below to find the corresponding local cards.

The search used English and Chinese exercise titles and terms, including Go concurrency exercises, concurrency quizzes, goroutine exercises, channel puzzles, worker pool, synchronization problems, and Go distributed systems labs. Sources were traced through course catalogs, textbook numbers, repository exercises, and tests. Code links are pinned to the revisions reviewed. Courses, online judges, and official articles link to their original pages.

Translations, reprints, alternative implementations, and close variants share an ID. A different acceptance goal gets a separate exercise, as with crawling a cyclic graph, limiting starts per second, and building a cancellable offline mirror. The local tasks and acceptance examples were written for this repository. Links and notes identify membership requirements, textbook exercise numbers, companion code, and adaptations of official examples.

## Official courses and technical references

### A Tour of Go

Both named exercises from the concurrency section are included. The site provides editable Go starter code and sample inputs. [Source](https://go.dev/tour/concurrency/1)

**Related exercises (2)**  [L1-17](exercises/01-goroutines-and-channels.md#l1-17) · [L3-18](exercises/03-pipelines-and-workers.md#l3-18)

### The Go Blog and diagnostics documentation

The pipeline, race detector, testing/synctest, block profiling, and execution tracing materials are adapted into testable exercises. Each card identifies its source as an adaptation of an official example. [Source](https://go.dev/doc/)

**Related exercises (6)**  [L5-13](exercises/05-debugging-and-measurement.md#l5-13) · [L5-16](exercises/05-debugging-and-measurement.md#l5-16) · [L5-17](exercises/05-debugging-and-measurement.md#l5-17) · [L5-25](exercises/05-debugging-and-measurement.md#l5-25) · [L5-26](exercises/05-debugging-and-measurement.md#l5-26) · [L7-08](exercises/07-projects-and-labs.md#l7-08)

## Online exercises and courses

### Golings

The index covers 22 exercises from eight groups, Concurrent, Channels, Select, Sync, Context, Concurrency Patterns, Goroutine Safety, and Synctest. Links point to the corresponding Go tests. The official catalog also has Playground links. [Source](https://golings.madhan.app/catalog/)

**Related exercises (21)**  [L1-01](exercises/01-goroutines-and-channels.md#l1-01) · [L1-03](exercises/01-goroutines-and-channels.md#l1-03) · [L1-04](exercises/01-goroutines-and-channels.md#l1-04) · [L1-06](exercises/01-goroutines-and-channels.md#l1-06) · [L1-12](exercises/01-goroutines-and-channels.md#l1-12) · [L1-13](exercises/01-goroutines-and-channels.md#l1-13) · [L1-15](exercises/01-goroutines-and-channels.md#l1-15) · [L2-01](exercises/02-shared-state.md#l2-01) · [L2-02](exercises/02-shared-state.md#l2-02) · [L2-05](exercises/02-shared-state.md#l2-05) · [L2-06](exercises/02-shared-state.md#l2-06) · [L2-11](exercises/02-shared-state.md#l2-11) · [L3-07](exercises/03-pipelines-and-workers.md#l3-07) · [L3-09](exercises/03-pipelines-and-workers.md#l3-09) · [L3-11](exercises/03-pipelines-and-workers.md#l3-11) · [L4-01](exercises/04-cancellation-and-limits.md#l4-01) · [L4-03](exercises/04-cancellation-and-limits.md#l4-03) · [L4-09](exercises/04-cancellation-and-limits.md#l4-09) · [L4-10](exercises/04-cancellation-and-limits.md#l4-10) · [L5-16](exercises/05-debugging-and-measurement.md#l5-16) · [L5-17](exercises/05-debugging-and-measurement.md#l5-17)

### Exercism Go Track

All four exercises tagged with concurrency in the track configuration are included. Each link goes to a directory with the Go interface and tests. The concurrency tasks in Robot Simulator are steps 2 and 3. PaaS I/O specifies its concurrency guarantees in interface.go. [Source](https://github.com/exercism/go/blob/2f585bfb2d747b57b1031585de881d36902fd635/config.json)

**Related exercises (4)**  [L2-07](exercises/02-shared-state.md#l2-07) · [L2-08](exercises/02-shared-state.md#l2-08) · [L3-06](exercises/03-pipelines-and-workers.md#l3-06) · [L7-20](exercises/07-projects-and-labs.md#l7-20)

### LeetCode concurrency problems

The index includes 1114, 1115, 1116, 1117, 1188, 1195, 1226, 1242, and 1279. Drive the original callbacks locally with goroutines. The full statements for 1188, 1242, and 1279 require membership. Check the platform for supported submission languages. [Source](https://leetcode.cn/problem-list/concurrency/)

**Related exercises (9)**  [L1-09](exercises/01-goroutines-and-channels.md#l1-09) · [L1-11](exercises/01-goroutines-and-channels.md#l1-11) · [L2-15](exercises/02-shared-state.md#l2-15) · [L2-21](exercises/02-shared-state.md#l2-21) · [L3-16](exercises/03-pipelines-and-workers.md#l3-16) · [L6-10](exercises/06-synchronization-puzzles.md#l6-10) · [L6-11](exercises/06-synchronization-puzzles.md#l6-11) · [L6-28](exercises/06-synchronization-puzzles.md#l6-28) · [L7-06](exercises/07-projects-and-labs.md#l7-06)

### Jon Calhoun · Gophercises

Quiz Game supplies the overall countdown. Quiet HN covers concurrent requests, ordering, filtering, and caching. The author’s two public project READMEs describe the requirements. [Source](https://gophercises.com/)

**Related exercises (2)**  [L4-02](exercises/04-cancellation-and-limits.md#l4-02) · [L7-12](exercises/07-projects-and-labs.md#l7-12)

### University of California, Irvine · Concurrency in Go

The public syllabus lists the four-way sort in module 3 and dining philosophers in module 4. The local acceptance criteria follow the project goals. Full peer review and submissions are available on the course platform. [Source](https://www.coursera.org/learn/golang-concurrency)

**Related exercises (2)**  [L3-15](exercises/03-pipelines-and-workers.md#l3-15) · [L6-10](exercises/06-synchronization-puzzles.md#l6-10)

### MIT 6.5840 · Distributed Systems

Labs 1–5 were reviewed against the spring 2026 edition. Raft is split into 3A/B and 3C/D. The sharded service covers required parts A–C. Each lab page explains how to get the code and tests and what each stage requires. [Source](https://pdos.csail.mit.edu/6.824/schedule.html)

**Related exercises (6)**  [L7-23](exercises/07-projects-and-labs.md#l7-23) · [L7-24](exercises/07-projects-and-labs.md#l7-24) · [L7-25](exercises/07-projects-and-labs.md#l7-25) · [L7-26](exercises/07-projects-and-labs.md#l7-26) · [L7-27](exercises/07-projects-and-labs.md#l7-27) · [L7-28](exercises/07-projects-and-labs.md#l7-28)

## Go exercise repositories

### Long Hoang · Go Concurrency Exercises

All six challenges in directories 0–5 are included. Some have automated tests. The producer/consumer, service duration, and SIGINT exercises use sample programs to observe behavior. [Source](https://github.com/loong/go-concurrency-exercises)

**Related exercises (6)**  [L3-03](exercises/03-pipelines-and-workers.md#l3-03) · [L4-20](exercises/04-cancellation-and-limits.md#l4-20) · [L4-26](exercises/04-cancellation-and-limits.md#l4-26) · [L7-13](exercises/07-projects-and-labs.md#l7-13) · [L7-14](exercises/07-projects-and-labs.md#l7-14) · [L7-19](exercises/07-projects-and-labs.md#l7-19)

### Foad Hoseyni · Go Concurrency Patterns

The conc directory has eight exercises and syncx has nine, each with a corresponding test. Some files already contain implementations. Use the interface and tests to try your own. The linked revision specifies Go 1.27 in go.mod. [Source](https://github.com/foadHoseyni/go-concurrency-patterns)

**Related exercises (17)**  [L2-04](exercises/02-shared-state.md#l2-04) · [L2-11](exercises/02-shared-state.md#l2-11) · [L2-14](exercises/02-shared-state.md#l2-14) · [L2-19](exercises/02-shared-state.md#l2-19) · [L3-02](exercises/03-pipelines-and-workers.md#l3-02) · [L3-09](exercises/03-pipelines-and-workers.md#l3-09) · [L3-11](exercises/03-pipelines-and-workers.md#l3-11) · [L4-03](exercises/04-cancellation-and-limits.md#l4-03) · [L4-08](exercises/04-cancellation-and-limits.md#l4-08) · [L4-14](exercises/04-cancellation-and-limits.md#l4-14) · [L4-18](exercises/04-cancellation-and-limits.md#l4-18) · [L4-21](exercises/04-cancellation-and-limits.md#l4-21) · [L4-24](exercises/04-cancellation-and-limits.md#l4-24) · [L4-25](exercises/04-cancellation-and-limits.md#l4-25) · [L7-04](exercises/07-projects-and-labs.md#l7-04) · [L7-15](exercises/07-projects-and-labs.md#l7-15) · [L7-18](exercises/07-projects-and-labs.md#l7-18)

### Go Concurrency Quizzes · i474232898

All 21 challenges in the author’s index link to their specific READMEs. They include interfaces, example usage, and stream composition problems such as tee, bridge, and or-channel. [Source](https://github.com/i474232898/go-concurrency-quizzes)

**Related exercises (20)**  [L3-08](exercises/03-pipelines-and-workers.md#l3-08) · [L3-09](exercises/03-pipelines-and-workers.md#l3-09) · [L3-11](exercises/03-pipelines-and-workers.md#l3-11) · [L3-13](exercises/03-pipelines-and-workers.md#l3-13) · [L3-19](exercises/03-pipelines-and-workers.md#l3-19) · [L3-20](exercises/03-pipelines-and-workers.md#l3-20) · [L3-21](exercises/03-pipelines-and-workers.md#l3-21) · [L3-23](exercises/03-pipelines-and-workers.md#l3-23) · [L3-28](exercises/03-pipelines-and-workers.md#l3-28) · [L4-03](exercises/04-cancellation-and-limits.md#l4-03) · [L4-04](exercises/04-cancellation-and-limits.md#l4-04) · [L4-05](exercises/04-cancellation-and-limits.md#l4-05) · [L4-06](exercises/04-cancellation-and-limits.md#l4-06) · [L4-07](exercises/04-cancellation-and-limits.md#l4-07) · [L4-08](exercises/04-cancellation-and-limits.md#l4-08) · [L4-13](exercises/04-cancellation-and-limits.md#l4-13) · [L4-18](exercises/04-cancellation-and-limits.md#l4-18) · [L4-28](exercises/04-cancellation-and-limits.md#l4-28) · [L6-03](exercises/06-synchronization-puzzles.md#l6-03) · [L6-04](exercises/06-synchronization-puzzles.md#l6-04)

### Dany Jacob · Go Concurrency Exercises

All 21 numbered topics were reviewed. Each card selects a specific function or fault. The source files contain additional tasks. The first 20 have matching test files, and topic 21 is itself a testing exercise. [Source](https://github.com/danyjacob45/go-concurrency-exercises)

**Related exercises (41)**  [L1-03](exercises/01-goroutines-and-channels.md#l1-03) · [L1-04](exercises/01-goroutines-and-channels.md#l1-04) · [L1-05](exercises/01-goroutines-and-channels.md#l1-05) · [L1-12](exercises/01-goroutines-and-channels.md#l1-12) · [L1-13](exercises/01-goroutines-and-channels.md#l1-13) · [L2-02](exercises/02-shared-state.md#l2-02) · [L2-03](exercises/02-shared-state.md#l2-03) · [L2-05](exercises/02-shared-state.md#l2-05) · [L2-09](exercises/02-shared-state.md#l2-09) · [L2-15](exercises/02-shared-state.md#l2-15) · [L2-16](exercises/02-shared-state.md#l2-16) · [L3-01](exercises/03-pipelines-and-workers.md#l3-01) · [L3-07](exercises/03-pipelines-and-workers.md#l3-07) · [L3-10](exercises/03-pipelines-and-workers.md#l3-10) · [L3-11](exercises/03-pipelines-and-workers.md#l3-11) · [L3-12](exercises/03-pipelines-and-workers.md#l3-12) · [L3-13](exercises/03-pipelines-and-workers.md#l3-13) · [L3-14](exercises/03-pipelines-and-workers.md#l3-14) · [L3-27](exercises/03-pipelines-and-workers.md#l3-27) · [L4-01](exercises/04-cancellation-and-limits.md#l4-01) · [L4-10](exercises/04-cancellation-and-limits.md#l4-10) · [L4-11](exercises/04-cancellation-and-limits.md#l4-11) · [L4-14](exercises/04-cancellation-and-limits.md#l4-14) · [L4-19](exercises/04-cancellation-and-limits.md#l4-19) · [L4-21](exercises/04-cancellation-and-limits.md#l4-21) · [L4-22](exercises/04-cancellation-and-limits.md#l4-22) · [L4-23](exercises/04-cancellation-and-limits.md#l4-23) · [L4-29](exercises/04-cancellation-and-limits.md#l4-29) · [L5-03](exercises/05-debugging-and-measurement.md#l5-03) · [L5-06](exercises/05-debugging-and-measurement.md#l5-06) · [L5-07](exercises/05-debugging-and-measurement.md#l5-07) · [L5-08](exercises/05-debugging-and-measurement.md#l5-08) · [L5-11](exercises/05-debugging-and-measurement.md#l5-11) · [L5-12](exercises/05-debugging-and-measurement.md#l5-12) · [L5-14](exercises/05-debugging-and-measurement.md#l5-14) · [L5-15](exercises/05-debugging-and-measurement.md#l5-15) · [L5-18](exercises/05-debugging-and-measurement.md#l5-18) · [L5-27](exercises/05-debugging-and-measurement.md#l5-27) · [L7-15](exercises/07-projects-and-labs.md#l7-15) · [L7-16](exercises/07-projects-and-labs.md#l7-16) · [L7-22](exercises/07-projects-and-labs.md#l7-22)

### Ardan Labs · Ultimate Go Training

The cards link to one goroutines template, four channels templates, and one data_race template. Each link opens a starter file, with reference solutions in an adjacent exercise directory. [Source](https://github.com/ardanlabs/gotraining/tree/b906d60a4f9174d4953f258c849fa8e881a142e6/topics/go/concurrency)

**Related exercises (6)**  [L1-01](exercises/01-goroutines-and-channels.md#l1-01) · [L1-08](exercises/01-goroutines-and-channels.md#l1-08) · [L1-18](exercises/01-goroutines-and-channels.md#l1-18) · [L1-19](exercises/01-goroutines-and-channels.md#l1-19) · [L4-27](exercises/04-cancellation-and-limits.md#l4-27) · [L5-08](exercises/05-debugging-and-measurement.md#l5-08)

### Learnly · Concurrency in Go

Channel, lock, condition variable, and image pipeline exercises were selected from the public course’s 01-exercise and 02-exercise directories. The links point to the starter source. [Source](https://github.com/andcloudio/go-concurrency-exercises)

**Related exercises (8)**  [L1-02](exercises/01-goroutines-and-channels.md#l1-02) · [L1-03](exercises/01-goroutines-and-channels.md#l1-03) · [L1-06](exercises/01-goroutines-and-channels.md#l1-06) · [L1-07](exercises/01-goroutines-and-channels.md#l1-07) · [L2-02](exercises/02-shared-state.md#l2-02) · [L2-13](exercises/02-shared-state.md#l2-13) · [L3-07](exercises/03-pipelines-and-workers.md#l3-07) · [L7-10](exercises/07-projects-and-labs.md#l7-10)

### Hugo Cruz · Golang Concurrency Exercises

All nine short exercises in the README are mapped to local cards for introductory practice. Each link points to the lines for its exercise. [Source](https://github.com/Hugo-cruz/golang-concurrency-exercises)

**Related exercises (9)**  [L1-01](exercises/01-goroutines-and-channels.md#l1-01) · [L1-02](exercises/01-goroutines-and-channels.md#l1-02) · [L1-12](exercises/01-goroutines-and-channels.md#l1-12) · [L2-01](exercises/02-shared-state.md#l2-01) · [L2-02](exercises/02-shared-state.md#l2-02) · [L3-09](exercises/03-pipelines-and-workers.md#l3-09) · [L3-11](exercises/03-pipelines-and-workers.md#l3-11) · [L4-03](exercises/04-cancellation-and-limits.md#l4-03) · [L5-07](exercises/05-debugging-and-measurement.md#l5-07)

## Books and companion code

### Donovan and Kernighan · The Go Programming Language

The index covers all 21 end-of-chapter exercises numbered 8.1–8.15 and 9.1–9.6. The numbers match the book. Public links point to related examples in the authors’ repository. The full statements are in the book. [Source](https://www.gopl.io/)

**Related exercises (16)**  [L2-10](exercises/02-shared-state.md#l2-10) · [L2-18](exercises/02-shared-state.md#l2-18) · [L3-17](exercises/03-pipelines-and-workers.md#l3-17) · [L3-18](exercises/03-pipelines-and-workers.md#l3-18) · [L4-12](exercises/04-cancellation-and-limits.md#l4-12) · [L5-19](exercises/05-debugging-and-measurement.md#l5-19) · [L5-20](exercises/05-debugging-and-measurement.md#l5-20) · [L5-21](exercises/05-debugging-and-measurement.md#l5-21) · [L7-01](exercises/07-projects-and-labs.md#l7-01) · [L7-02](exercises/07-projects-and-labs.md#l7-02) · [L7-03](exercises/07-projects-and-labs.md#l7-03) · [L7-04](exercises/07-projects-and-labs.md#l7-04) · [L7-05](exercises/07-projects-and-labs.md#l7-05) · [L7-06](exercises/07-projects-and-labs.md#l7-06) · [L7-07](exercises/07-projects-and-labs.md#l7-07) · [L7-15](exercises/07-projects-and-labs.md#l7-15)

### James Cutajar · Learn Concurrent Programming with Go

The author’s exercises directory contains Go code for 37 distinct exercise numbers. Exercises 6.3 and 7.2 each have two variants. Some links open the author’s implementation directly. Use the exercise numbers to find the problems in the Manning book. [Source](https://github.com/cutajarj/ConcurrentProgrammingWithGo/tree/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises)

**Related exercises (27)**  [L1-05](exercises/01-goroutines-and-channels.md#l1-05) · [L1-20](exercises/01-goroutines-and-channels.md#l1-20) · [L2-12](exercises/02-shared-state.md#l2-12) · [L2-17](exercises/02-shared-state.md#l2-17) · [L3-02](exercises/03-pipelines-and-workers.md#l3-02) · [L3-04](exercises/03-pipelines-and-workers.md#l3-04) · [L3-05](exercises/03-pipelines-and-workers.md#l3-05) · [L3-06](exercises/03-pipelines-and-workers.md#l3-06) · [L3-22](exercises/03-pipelines-and-workers.md#l3-22) · [L3-24](exercises/03-pipelines-and-workers.md#l3-24) · [L3-25](exercises/03-pipelines-and-workers.md#l3-25) · [L3-26](exercises/03-pipelines-and-workers.md#l3-26) · [L4-01](exercises/04-cancellation-and-limits.md#l4-01) · [L4-16](exercises/04-cancellation-and-limits.md#l4-16) · [L4-19](exercises/04-cancellation-and-limits.md#l4-19) · [L5-10](exercises/05-debugging-and-measurement.md#l5-10) · [L5-22](exercises/05-debugging-and-measurement.md#l5-22) · [L5-23](exercises/05-debugging-and-measurement.md#l5-23) · [L5-24](exercises/05-debugging-and-measurement.md#l5-24) · [L6-02](exercises/06-synchronization-puzzles.md#l6-02) · [L6-05](exercises/06-synchronization-puzzles.md#l6-05) · [L6-08](exercises/06-synchronization-puzzles.md#l6-08) · [L6-09](exercises/06-synchronization-puzzles.md#l6-09) · [L7-09](exercises/07-projects-and-labs.md#l7-09) · [L7-11](exercises/07-projects-and-labs.md#l7-11) · [L7-17](exercises/07-projects-and-labs.md#l7-17) · [L7-21](exercises/07-projects-and-labs.md#l7-21)

### Jon Bodner · Learning Go, second edition

All three exercises from chapter 12 are included. In the author’s exercise_solutions files, the prompt appears at the top and the reference implementation follows. [Source](https://github.com/learning-go-book-2e/ch12)

**Related exercises (3)**  [L1-15](exercises/01-goroutines-and-channels.md#l1-15) · [L1-16](exercises/01-goroutines-and-channels.md#l1-16) · [L2-10](exercises/02-shared-state.md#l2-10)

### Chris James · Learn Go with Tests

The selected programming tasks come from Concurrency, Select, Sync, Context, and Context-aware readers. Each chapter starts with tests and follows the evolution of an implementation. [Source](https://github.com/quii/learn-go-with-tests)

**Related exercises (5)**  [L2-01](exercises/02-shared-state.md#l2-01) · [L3-01](exercises/03-pipelines-and-workers.md#l3-01) · [L4-09](exercises/04-cancellation-and-limits.md#l4-09) · [L4-12](exercises/04-cancellation-and-limits.md#l4-12) · [L4-17](exercises/04-cancellation-and-limits.md#l4-17)

### Allen B. Downey · The Little Book of Semaphores

The author’s online edition provides the sections on basic synchronization, classic problems, and additional puzzles. The originals use semaphore pseudocode. The local cards model the roles in Go, record events, and check constraints. Many original sections include hints and solutions. [Source](https://allendowney.github.io/LittleBookOfSemaphores/)

**Related exercises (29)**  [L1-09](exercises/01-goroutines-and-channels.md#l1-09) · [L1-10](exercises/01-goroutines-and-channels.md#l1-10) · [L2-15](exercises/02-shared-state.md#l2-15) · [L2-16](exercises/02-shared-state.md#l2-16) · [L2-20](exercises/02-shared-state.md#l2-20) · [L3-03](exercises/03-pipelines-and-workers.md#l3-03) · [L4-18](exercises/04-cancellation-and-limits.md#l4-18) · [L5-10](exercises/05-debugging-and-measurement.md#l5-10) · [L6-01](exercises/06-synchronization-puzzles.md#l6-01) · [L6-06](exercises/06-synchronization-puzzles.md#l6-06) · [L6-07](exercises/06-synchronization-puzzles.md#l6-07) · [L6-10](exercises/06-synchronization-puzzles.md#l6-10) · [L6-11](exercises/06-synchronization-puzzles.md#l6-11) · [L6-12](exercises/06-synchronization-puzzles.md#l6-12) · [L6-13](exercises/06-synchronization-puzzles.md#l6-13) · [L6-14](exercises/06-synchronization-puzzles.md#l6-14) · [L6-15](exercises/06-synchronization-puzzles.md#l6-15) · [L6-16](exercises/06-synchronization-puzzles.md#l6-16) · [L6-17](exercises/06-synchronization-puzzles.md#l6-17) · [L6-18](exercises/06-synchronization-puzzles.md#l6-18) · [L6-19](exercises/06-synchronization-puzzles.md#l6-19) · [L6-20](exercises/06-synchronization-puzzles.md#l6-20) · [L6-21](exercises/06-synchronization-puzzles.md#l6-21) · [L6-22](exercises/06-synchronization-puzzles.md#l6-22) · [L6-23](exercises/06-synchronization-puzzles.md#l6-23) · [L6-24](exercises/06-synchronization-puzzles.md#l6-24) · [L6-25](exercises/06-synchronization-puzzles.md#l6-25) · [L6-26](exercises/06-synchronization-puzzles.md#l6-26) · [L6-27](exercises/06-synchronization-puzzles.md#l6-27)

## Chinese-language authors and interview problems

### Tapir · Go 101 Quizzes

The Channel 1 quiz asks you to predict select behavior. The original page includes the program, answer choices, and a way to run it. Make your prediction before checking the output. [Source](https://go101.org/quizzes/101.html)

**Related exercises (1)**  [L1-14](exercises/01-goroutines-and-channels.md#l1-14)

### lifei6671 · interview-go

The repository supplies exercises on alternating output, throttling by IP, Wait with a timeout, concurrent search, and closing channels. The quiz reprinted as Q015 is attributed separately to its original author, Colobu. [Source](https://github.com/lifei6671/interview-go)

**Related exercises (5)**  [L1-05](exercises/01-goroutines-and-channels.md#l1-05) · [L1-11](exercises/01-goroutines-and-channels.md#l1-11) · [L4-11](exercises/04-cancellation-and-limits.md#l4-11) · [L4-15](exercises/04-cancellation-and-limits.md#l4-15) · [L4-22](exercises/04-cancellation-and-limits.md#l4-22)

### Colobu · Go concurrency quizzes

The index covers the article’s 12 quizzes, retaining the author’s numbering of 1–11 and 13. For older loop-capture questions, the acceptance criteria take the module’s Go language version into account. [Source](https://colobu.com/2019/04/28/go-concurrency-quizzes/)

**Related exercises (11)**  [L2-06](exercises/02-shared-state.md#l2-06) · [L5-01](exercises/05-debugging-and-measurement.md#l5-01) · [L5-02](exercises/05-debugging-and-measurement.md#l5-02) · [L5-03](exercises/05-debugging-and-measurement.md#l5-03) · [L5-04](exercises/05-debugging-and-measurement.md#l5-04) · [L5-05](exercises/05-debugging-and-measurement.md#l5-05) · [L5-06](exercises/05-debugging-and-measurement.md#l5-06) · [L5-09](exercises/05-debugging-and-measurement.md#l5-09) · [L5-11](exercises/05-debugging-and-measurement.md#l5-11) · [L5-12](exercises/05-debugging-and-measurement.md#l5-12) · [L5-18](exercises/05-debugging-and-measurement.md#l5-18)

### Colobu · Go synchronization workshop

The workshop’s Go examples for dining philosophers, H₂O, and FizzBuzz are linked to the corresponding classic problems for comparison of Go APIs and tests. [Source](https://github.com/smallnest/dive-to-gosync-workshop)

**Related exercises (3)**  [L3-16](exercises/03-pipelines-and-workers.md#l3-16) · [L6-10](exercises/06-synchronization-puzzles.md#l6-10) · [L6-11](exercises/06-synchronization-puzzles.md#l6-11)

### Li Wenzhou · Go concurrency fundamentals

The goroutine section includes a loop-variable prediction exercise. Use the module’s go directive to distinguish old and new loop semantics. [Source](https://liwenzhou.com/posts/go/concurrence/)

**Related exercises (1)**  [L5-01](exercises/05-debugging-and-measurement.md#l5-01)

## Verification of the original inventory

The original review covered the tasks, acceptance criteria, and sources for 181 exercise IDs and the 394 internal links then present. Of 306 distinct external URLs, 210 GitHub file, directory, or line links were checked against 17 pinned commits. The remaining 96 URLs were checked against their public pages and anchors. The source review took place on 2026-12-03. Each card now also links to its local TDD exercise.

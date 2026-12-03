# 题源与收录范围

[English](SOURCES.md) · 简体中文

[返回练习路线](docs/learning-path.zh-CN.md)

检索日期为 2026-12-03。按题集、课程或出版物归为 25 组，一项练习可以关联多个来源。下列编号直接跳到仓库题面，关联数量适合查找某个题源在各层的位置。

检索使用了中英文题名及关键词，包括 Go 并发练习、并发小测、goroutine exercises、channel puzzles、worker pool、synchronization problems 和 Go distributed systems labs。沿课程目录、教材习题号和仓库的练习、测试文件逐项定位。代码仓库链接固定到检索时的提交。课程、在线评测和官方文章保留其原始页面。

同一个练习的译名、转载、不同实现和相近变体共用编号。验收目标改变时单独设题，例如带环抓取、按秒限速和可取消的离线镜像。中文任务与验收示例由本仓库编写。平台会员状态、书后题的题号、配套代码和官方案例改编均在链接或题源说明中标明。

## 官方课程与技术资料

### A Tour of Go

并发章节的两道命名练习均已收录。网页提供可编辑的 Go 骨架和示例输入。 [来源入口](https://go.dev/tour/concurrency/1)

**关联练习（2）**　[L1-17](exercises/01-goroutines-and-channels.zh-CN.md#l1-17) · [L3-18](exercises/03-pipelines-and-workers.zh-CN.md#l3-18)

### Go 官方博客与诊断文档

从管道、竞态检测、testing/synctest、阻塞采样和执行跟踪材料提炼出可验证的任务。每道相关题均标为「官方案例改编」。 [来源入口](https://go.dev/doc/)

**关联练习（6）**　[L5-13](exercises/05-debugging-and-measurement.zh-CN.md#l5-13) · [L5-16](exercises/05-debugging-and-measurement.zh-CN.md#l5-16) · [L5-17](exercises/05-debugging-and-measurement.zh-CN.md#l5-17) · [L5-25](exercises/05-debugging-and-measurement.zh-CN.md#l5-25) · [L5-26](exercises/05-debugging-and-measurement.zh-CN.md#l5-26) · [L7-08](exercises/07-projects-and-labs.zh-CN.md#l7-08)

## 在线练习与课程

### Golings

核对 Concurrent、Channels、Select、Sync、Context、Concurrency Patterns、Goroutine Safety 和 Synctest 八组的 22 个练习。每个链接直达对应的 Go 测试，官网目录另有 Playground 入口。 [来源入口](https://golings.madhan.app/catalog/)

**关联练习（21）**　[L1-01](exercises/01-goroutines-and-channels.zh-CN.md#l1-01) · [L1-03](exercises/01-goroutines-and-channels.zh-CN.md#l1-03) · [L1-04](exercises/01-goroutines-and-channels.zh-CN.md#l1-04) · [L1-06](exercises/01-goroutines-and-channels.zh-CN.md#l1-06) · [L1-12](exercises/01-goroutines-and-channels.zh-CN.md#l1-12) · [L1-13](exercises/01-goroutines-and-channels.zh-CN.md#l1-13) · [L1-15](exercises/01-goroutines-and-channels.zh-CN.md#l1-15) · [L2-01](exercises/02-shared-state.zh-CN.md#l2-01) · [L2-02](exercises/02-shared-state.zh-CN.md#l2-02) · [L2-05](exercises/02-shared-state.zh-CN.md#l2-05) · [L2-06](exercises/02-shared-state.zh-CN.md#l2-06) · [L2-11](exercises/02-shared-state.zh-CN.md#l2-11) · [L3-07](exercises/03-pipelines-and-workers.zh-CN.md#l3-07) · [L3-09](exercises/03-pipelines-and-workers.zh-CN.md#l3-09) · [L3-11](exercises/03-pipelines-and-workers.zh-CN.md#l3-11) · [L4-01](exercises/04-cancellation-and-limits.zh-CN.md#l4-01) · [L4-03](exercises/04-cancellation-and-limits.zh-CN.md#l4-03) · [L4-09](exercises/04-cancellation-and-limits.zh-CN.md#l4-09) · [L4-10](exercises/04-cancellation-and-limits.zh-CN.md#l4-10) · [L5-16](exercises/05-debugging-and-measurement.zh-CN.md#l5-16) · [L5-17](exercises/05-debugging-and-measurement.zh-CN.md#l5-17)

### Exercism Go Track

纳入轨道配置中列有 concurrency 主题的全部四题。链接直达含 Go 接口和测试的题目目录。Robot Simulator 的并发部分在第 2、3 步，PaaS I/O 的并发保证写在 interface.go。 [来源入口](https://github.com/exercism/go/blob/2f585bfb2d747b57b1031585de881d36902fd635/config.json)

**关联练习（4）**　[L2-07](exercises/02-shared-state.zh-CN.md#l2-07) · [L2-08](exercises/02-shared-state.zh-CN.md#l2-08) · [L3-06](exercises/03-pipelines-and-workers.zh-CN.md#l3-06) · [L7-20](exercises/07-projects-and-labs.zh-CN.md#l7-20)

### 力扣多线程题单

收录 1114、1115、1116、1117、1188、1195、1226、1242、1279 九题。可以在本地用 goroutine 驱动原题回调。1188、1242、1279 的完整平台题面标记为会员内容，各题的在线提交语言以平台为准。 [来源入口](https://leetcode.cn/problem-list/concurrency/)

**关联练习（9）**　[L1-09](exercises/01-goroutines-and-channels.zh-CN.md#l1-09) · [L1-11](exercises/01-goroutines-and-channels.zh-CN.md#l1-11) · [L2-15](exercises/02-shared-state.zh-CN.md#l2-15) · [L2-21](exercises/02-shared-state.zh-CN.md#l2-21) · [L3-16](exercises/03-pipelines-and-workers.zh-CN.md#l3-16) · [L6-10](exercises/06-synchronization-puzzles.zh-CN.md#l6-10) · [L6-11](exercises/06-synchronization-puzzles.zh-CN.md#l6-11) · [L6-28](exercises/06-synchronization-puzzles.zh-CN.md#l6-28) · [L7-06](exercises/07-projects-and-labs.zh-CN.md#l7-06)

### Jon Calhoun · Gophercises

收录 Quiz Game 的整场倒计时和 Quiet HN 的并发请求、排序、过滤与缓存。作者公开的两份项目 README 给出了具体要求。 [来源入口](https://gophercises.com/)

**关联练习（2）**　[L4-02](exercises/04-cancellation-and-limits.zh-CN.md#l4-02) · [L7-12](exercises/07-projects-and-labs.zh-CN.md#l7-12)

### 加州大学欧文分校 · Concurrency in Go

公开课程大纲列出模块 3 的四段排序与模块 4 的哲学家就餐。按项目目标编写本地验收，完整的同伴评审和提交入口由课程平台提供。 [来源入口](https://www.coursera.org/learn/golang-concurrency)

**关联练习（2）**　[L3-15](exercises/03-pipelines-and-workers.zh-CN.md#l3-15) · [L6-10](exercises/06-synchronization-puzzles.zh-CN.md#l6-10)

### MIT 6.5840 · Distributed Systems

按 2026 年春季版逐一核对 Lab 1–5。Raft 以 3A/B、3C/D 分两步。分片服务覆盖必做的 A–C。各实验页提供代码获取方法、测试套件和阶段说明。 [来源入口](https://pdos.csail.mit.edu/6.824/schedule.html)

**关联练习（6）**　[L7-23](exercises/07-projects-and-labs.zh-CN.md#l7-23) · [L7-24](exercises/07-projects-and-labs.zh-CN.md#l7-24) · [L7-25](exercises/07-projects-and-labs.zh-CN.md#l7-25) · [L7-26](exercises/07-projects-and-labs.zh-CN.md#l7-26) · [L7-27](exercises/07-projects-and-labs.zh-CN.md#l7-27) · [L7-28](exercises/07-projects-and-labs.zh-CN.md#l7-28)

## Go 专项练习仓库

### Long Hoang · Go Concurrency Exercises

目录 0–5 的六项挑战全部收录。有些题带自动测试，生产者与消费者、服务时长和 SIGINT 等题用示例程序观察行为。 [来源入口](https://github.com/loong/go-concurrency-exercises)

**关联练习（6）**　[L3-03](exercises/03-pipelines-and-workers.zh-CN.md#l3-03) · [L4-20](exercises/04-cancellation-and-limits.zh-CN.md#l4-20) · [L4-26](exercises/04-cancellation-and-limits.zh-CN.md#l4-26) · [L7-13](exercises/07-projects-and-labs.zh-CN.md#l7-13) · [L7-14](exercises/07-projects-and-labs.zh-CN.md#l7-14) · [L7-19](exercises/07-projects-and-labs.zh-CN.md#l7-19)

### Foad Hoseyni · Go Concurrency Patterns

按文件核对 conc 下 8 题和 syncx 下 9 题，每题有同名测试。部分文件已含实现，可从接口与测试独立重做。所链接版本的 go.mod 指定 Go 1.27。 [来源入口](https://github.com/foadHoseyni/go-concurrency-patterns)

**关联练习（17）**　[L2-04](exercises/02-shared-state.zh-CN.md#l2-04) · [L2-11](exercises/02-shared-state.zh-CN.md#l2-11) · [L2-14](exercises/02-shared-state.zh-CN.md#l2-14) · [L2-19](exercises/02-shared-state.zh-CN.md#l2-19) · [L3-02](exercises/03-pipelines-and-workers.zh-CN.md#l3-02) · [L3-09](exercises/03-pipelines-and-workers.zh-CN.md#l3-09) · [L3-11](exercises/03-pipelines-and-workers.zh-CN.md#l3-11) · [L4-03](exercises/04-cancellation-and-limits.zh-CN.md#l4-03) · [L4-08](exercises/04-cancellation-and-limits.zh-CN.md#l4-08) · [L4-14](exercises/04-cancellation-and-limits.zh-CN.md#l4-14) · [L4-18](exercises/04-cancellation-and-limits.zh-CN.md#l4-18) · [L4-21](exercises/04-cancellation-and-limits.zh-CN.md#l4-21) · [L4-24](exercises/04-cancellation-and-limits.zh-CN.md#l4-24) · [L4-25](exercises/04-cancellation-and-limits.zh-CN.md#l4-25) · [L7-04](exercises/07-projects-and-labs.zh-CN.md#l7-04) · [L7-15](exercises/07-projects-and-labs.zh-CN.md#l7-15) · [L7-18](exercises/07-projects-and-labs.zh-CN.md#l7-18)

### Go Concurrency Quizzes · i474232898

作者目录列出的 21 个挑战均已定位到具体 README。题面含接口、使用样例，以及 tee、bridge、or-channel 等流组合题。 [来源入口](https://github.com/i474232898/go-concurrency-quizzes)

**关联练习（20）**　[L3-08](exercises/03-pipelines-and-workers.zh-CN.md#l3-08) · [L3-09](exercises/03-pipelines-and-workers.zh-CN.md#l3-09) · [L3-11](exercises/03-pipelines-and-workers.zh-CN.md#l3-11) · [L3-13](exercises/03-pipelines-and-workers.zh-CN.md#l3-13) · [L3-19](exercises/03-pipelines-and-workers.zh-CN.md#l3-19) · [L3-20](exercises/03-pipelines-and-workers.zh-CN.md#l3-20) · [L3-21](exercises/03-pipelines-and-workers.zh-CN.md#l3-21) · [L3-23](exercises/03-pipelines-and-workers.zh-CN.md#l3-23) · [L3-28](exercises/03-pipelines-and-workers.zh-CN.md#l3-28) · [L4-03](exercises/04-cancellation-and-limits.zh-CN.md#l4-03) · [L4-04](exercises/04-cancellation-and-limits.zh-CN.md#l4-04) · [L4-05](exercises/04-cancellation-and-limits.zh-CN.md#l4-05) · [L4-06](exercises/04-cancellation-and-limits.zh-CN.md#l4-06) · [L4-07](exercises/04-cancellation-and-limits.zh-CN.md#l4-07) · [L4-08](exercises/04-cancellation-and-limits.zh-CN.md#l4-08) · [L4-13](exercises/04-cancellation-and-limits.zh-CN.md#l4-13) · [L4-18](exercises/04-cancellation-and-limits.zh-CN.md#l4-18) · [L4-28](exercises/04-cancellation-and-limits.zh-CN.md#l4-28) · [L6-03](exercises/06-synchronization-puzzles.zh-CN.md#l6-03) · [L6-04](exercises/06-synchronization-puzzles.zh-CN.md#l6-04)

### Dany Jacob · Go Concurrency Exercises

核对编号 01–21 的全部专题，题卡选取具体函数或故障。每个文件还含其他小题，前 20 个专题有同名测试文件，第 21 个专题本身是测试练习。 [来源入口](https://github.com/danyjacob45/go-concurrency-exercises)

**关联练习（41）**　[L1-03](exercises/01-goroutines-and-channels.zh-CN.md#l1-03) · [L1-04](exercises/01-goroutines-and-channels.zh-CN.md#l1-04) · [L1-05](exercises/01-goroutines-and-channels.zh-CN.md#l1-05) · [L1-12](exercises/01-goroutines-and-channels.zh-CN.md#l1-12) · [L1-13](exercises/01-goroutines-and-channels.zh-CN.md#l1-13) · [L2-02](exercises/02-shared-state.zh-CN.md#l2-02) · [L2-03](exercises/02-shared-state.zh-CN.md#l2-03) · [L2-05](exercises/02-shared-state.zh-CN.md#l2-05) · [L2-09](exercises/02-shared-state.zh-CN.md#l2-09) · [L2-15](exercises/02-shared-state.zh-CN.md#l2-15) · [L2-16](exercises/02-shared-state.zh-CN.md#l2-16) · [L3-01](exercises/03-pipelines-and-workers.zh-CN.md#l3-01) · [L3-07](exercises/03-pipelines-and-workers.zh-CN.md#l3-07) · [L3-10](exercises/03-pipelines-and-workers.zh-CN.md#l3-10) · [L3-11](exercises/03-pipelines-and-workers.zh-CN.md#l3-11) · [L3-12](exercises/03-pipelines-and-workers.zh-CN.md#l3-12) · [L3-13](exercises/03-pipelines-and-workers.zh-CN.md#l3-13) · [L3-14](exercises/03-pipelines-and-workers.zh-CN.md#l3-14) · [L3-27](exercises/03-pipelines-and-workers.zh-CN.md#l3-27) · [L4-01](exercises/04-cancellation-and-limits.zh-CN.md#l4-01) · [L4-10](exercises/04-cancellation-and-limits.zh-CN.md#l4-10) · [L4-11](exercises/04-cancellation-and-limits.zh-CN.md#l4-11) · [L4-14](exercises/04-cancellation-and-limits.zh-CN.md#l4-14) · [L4-19](exercises/04-cancellation-and-limits.zh-CN.md#l4-19) · [L4-21](exercises/04-cancellation-and-limits.zh-CN.md#l4-21) · [L4-22](exercises/04-cancellation-and-limits.zh-CN.md#l4-22) · [L4-23](exercises/04-cancellation-and-limits.zh-CN.md#l4-23) · [L4-29](exercises/04-cancellation-and-limits.zh-CN.md#l4-29) · [L5-03](exercises/05-debugging-and-measurement.zh-CN.md#l5-03) · [L5-06](exercises/05-debugging-and-measurement.zh-CN.md#l5-06) · [L5-07](exercises/05-debugging-and-measurement.zh-CN.md#l5-07) · [L5-08](exercises/05-debugging-and-measurement.zh-CN.md#l5-08) · [L5-11](exercises/05-debugging-and-measurement.zh-CN.md#l5-11) · [L5-12](exercises/05-debugging-and-measurement.zh-CN.md#l5-12) · [L5-14](exercises/05-debugging-and-measurement.zh-CN.md#l5-14) · [L5-15](exercises/05-debugging-and-measurement.zh-CN.md#l5-15) · [L5-18](exercises/05-debugging-and-measurement.zh-CN.md#l5-18) · [L5-27](exercises/05-debugging-and-measurement.zh-CN.md#l5-27) · [L7-15](exercises/07-projects-and-labs.zh-CN.md#l7-15) · [L7-16](exercises/07-projects-and-labs.zh-CN.md#l7-16) · [L7-22](exercises/07-projects-and-labs.zh-CN.md#l7-22)

### Ardan Labs · Ultimate Go Training

goroutines 的一份模板、channels 的四份模板和 data_race 的一份模板均已定位。链接指向 template 起始文件，相邻 exercise 目录有参考实现。 [来源入口](https://github.com/ardanlabs/gotraining/tree/b906d60a4f9174d4953f258c849fa8e881a142e6/topics/go/concurrency)

**关联练习（6）**　[L1-01](exercises/01-goroutines-and-channels.zh-CN.md#l1-01) · [L1-08](exercises/01-goroutines-and-channels.zh-CN.md#l1-08) · [L1-18](exercises/01-goroutines-and-channels.zh-CN.md#l1-18) · [L1-19](exercises/01-goroutines-and-channels.zh-CN.md#l1-19) · [L4-27](exercises/04-cancellation-and-limits.zh-CN.md#l4-27) · [L5-08](exercises/05-debugging-and-measurement.zh-CN.md#l5-08)

### Learnly · Concurrency in Go

从公开课程仓库的 01-exercise 和 02-exercise 选择 channel、锁、条件变量与图像流水线等练习，链接定位到起始源码。 [来源入口](https://github.com/andcloudio/go-concurrency-exercises)

**关联练习（8）**　[L1-02](exercises/01-goroutines-and-channels.zh-CN.md#l1-02) · [L1-03](exercises/01-goroutines-and-channels.zh-CN.md#l1-03) · [L1-06](exercises/01-goroutines-and-channels.zh-CN.md#l1-06) · [L1-07](exercises/01-goroutines-and-channels.zh-CN.md#l1-07) · [L2-02](exercises/02-shared-state.zh-CN.md#l2-02) · [L2-13](exercises/02-shared-state.zh-CN.md#l2-13) · [L3-07](exercises/03-pipelines-and-workers.zh-CN.md#l3-07) · [L7-10](exercises/07-projects-and-labs.zh-CN.md#l7-10)

### Hugo Cruz · Golang Concurrency Exercises

README 中列出的九道简短练习全部关联到题卡，用作入门对照，链接指向对应题目所在行。 [来源入口](https://github.com/Hugo-cruz/golang-concurrency-exercises)

**关联练习（9）**　[L1-01](exercises/01-goroutines-and-channels.zh-CN.md#l1-01) · [L1-02](exercises/01-goroutines-and-channels.zh-CN.md#l1-02) · [L1-12](exercises/01-goroutines-and-channels.zh-CN.md#l1-12) · [L2-01](exercises/02-shared-state.zh-CN.md#l2-01) · [L2-02](exercises/02-shared-state.zh-CN.md#l2-02) · [L3-09](exercises/03-pipelines-and-workers.zh-CN.md#l3-09) · [L3-11](exercises/03-pipelines-and-workers.zh-CN.md#l3-11) · [L4-03](exercises/04-cancellation-and-limits.zh-CN.md#l4-03) · [L5-07](exercises/05-debugging-and-measurement.zh-CN.md#l5-07)

## 教材与配套代码

### Donovan 与 Kernighan · The Go Programming Language

覆盖第 8 章 8.1–8.15 和第 9 章 9.1–9.6 共 21 道书后习题。题号对应原书，每题所附公开链接指向作者仓库里的相关基础示例，书中给出完整题面。 [来源入口](https://www.gopl.io/)

**关联练习（16）**　[L2-10](exercises/02-shared-state.zh-CN.md#l2-10) · [L2-18](exercises/02-shared-state.zh-CN.md#l2-18) · [L3-17](exercises/03-pipelines-and-workers.zh-CN.md#l3-17) · [L3-18](exercises/03-pipelines-and-workers.zh-CN.md#l3-18) · [L4-12](exercises/04-cancellation-and-limits.zh-CN.md#l4-12) · [L5-19](exercises/05-debugging-and-measurement.zh-CN.md#l5-19) · [L5-20](exercises/05-debugging-and-measurement.zh-CN.md#l5-20) · [L5-21](exercises/05-debugging-and-measurement.zh-CN.md#l5-21) · [L7-01](exercises/07-projects-and-labs.zh-CN.md#l7-01) · [L7-02](exercises/07-projects-and-labs.zh-CN.md#l7-02) · [L7-03](exercises/07-projects-and-labs.zh-CN.md#l7-03) · [L7-04](exercises/07-projects-and-labs.zh-CN.md#l7-04) · [L7-05](exercises/07-projects-and-labs.zh-CN.md#l7-05) · [L7-06](exercises/07-projects-and-labs.zh-CN.md#l7-06) · [L7-07](exercises/07-projects-and-labs.zh-CN.md#l7-07) · [L7-15](exercises/07-projects-and-labs.zh-CN.md#l7-15)

### James Cutajar · Learn Concurrent Programming with Go

覆盖作者 exercises 目录中有 Go 配套源码的 37 个不同题号。6.3、7.2 各有两份变体，部分链接直接展示作者实现。题号可用于翻查 Manning 原书。 [来源入口](https://github.com/cutajarj/ConcurrentProgrammingWithGo/tree/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises)

**关联练习（27）**　[L1-05](exercises/01-goroutines-and-channels.zh-CN.md#l1-05) · [L1-20](exercises/01-goroutines-and-channels.zh-CN.md#l1-20) · [L2-12](exercises/02-shared-state.zh-CN.md#l2-12) · [L2-17](exercises/02-shared-state.zh-CN.md#l2-17) · [L3-02](exercises/03-pipelines-and-workers.zh-CN.md#l3-02) · [L3-04](exercises/03-pipelines-and-workers.zh-CN.md#l3-04) · [L3-05](exercises/03-pipelines-and-workers.zh-CN.md#l3-05) · [L3-06](exercises/03-pipelines-and-workers.zh-CN.md#l3-06) · [L3-22](exercises/03-pipelines-and-workers.zh-CN.md#l3-22) · [L3-24](exercises/03-pipelines-and-workers.zh-CN.md#l3-24) · [L3-25](exercises/03-pipelines-and-workers.zh-CN.md#l3-25) · [L3-26](exercises/03-pipelines-and-workers.zh-CN.md#l3-26) · [L4-01](exercises/04-cancellation-and-limits.zh-CN.md#l4-01) · [L4-16](exercises/04-cancellation-and-limits.zh-CN.md#l4-16) · [L4-19](exercises/04-cancellation-and-limits.zh-CN.md#l4-19) · [L5-10](exercises/05-debugging-and-measurement.zh-CN.md#l5-10) · [L5-22](exercises/05-debugging-and-measurement.zh-CN.md#l5-22) · [L5-23](exercises/05-debugging-and-measurement.zh-CN.md#l5-23) · [L5-24](exercises/05-debugging-and-measurement.zh-CN.md#l5-24) · [L6-02](exercises/06-synchronization-puzzles.zh-CN.md#l6-02) · [L6-05](exercises/06-synchronization-puzzles.zh-CN.md#l6-05) · [L6-08](exercises/06-synchronization-puzzles.zh-CN.md#l6-08) · [L6-09](exercises/06-synchronization-puzzles.zh-CN.md#l6-09) · [L7-09](exercises/07-projects-and-labs.zh-CN.md#l7-09) · [L7-11](exercises/07-projects-and-labs.zh-CN.md#l7-11) · [L7-17](exercises/07-projects-and-labs.zh-CN.md#l7-17) · [L7-21](exercises/07-projects-and-labs.zh-CN.md#l7-21)

### Jon Bodner · Learning Go，第 2 版

收录第 12 章全部三题。作者的 exercise_solutions 文件顶部有题干，后半部分是参考实现。 [来源入口](https://github.com/learning-go-book-2e/ch12)

**关联练习（3）**　[L1-15](exercises/01-goroutines-and-channels.zh-CN.md#l1-15) · [L1-16](exercises/01-goroutines-and-channels.zh-CN.md#l1-16) · [L2-10](exercises/02-shared-state.zh-CN.md#l2-10)

### Chris James · Learn Go with Tests

选择 Concurrency、Select、Sync、Context 和 Context-aware readers 五章的编程任务。每章从测试开始，可对照阅读实现的演进。 [来源入口](https://github.com/quii/learn-go-with-tests)

**关联练习（5）**　[L2-01](exercises/02-shared-state.zh-CN.md#l2-01) · [L3-01](exercises/03-pipelines-and-workers.zh-CN.md#l3-01) · [L4-09](exercises/04-cancellation-and-limits.zh-CN.md#l4-09) · [L4-12](exercises/04-cancellation-and-limits.zh-CN.md#l4-12) · [L4-17](exercises/04-cancellation-and-limits.zh-CN.md#l4-17)

### Allen B. Downey · The Little Book of Semaphores

从作者网页版的基本同步、经典问题和拓展谜题逐节定位。原题使用信号量伪代码等写法，题卡要求用 Go 模拟角色、记录事件并验证约束。许多章节包含提示与解答。 [来源入口](https://allendowney.github.io/LittleBookOfSemaphores/)

**关联练习（29）**　[L1-09](exercises/01-goroutines-and-channels.zh-CN.md#l1-09) · [L1-10](exercises/01-goroutines-and-channels.zh-CN.md#l1-10) · [L2-15](exercises/02-shared-state.zh-CN.md#l2-15) · [L2-16](exercises/02-shared-state.zh-CN.md#l2-16) · [L2-20](exercises/02-shared-state.zh-CN.md#l2-20) · [L3-03](exercises/03-pipelines-and-workers.zh-CN.md#l3-03) · [L4-18](exercises/04-cancellation-and-limits.zh-CN.md#l4-18) · [L5-10](exercises/05-debugging-and-measurement.zh-CN.md#l5-10) · [L6-01](exercises/06-synchronization-puzzles.zh-CN.md#l6-01) · [L6-06](exercises/06-synchronization-puzzles.zh-CN.md#l6-06) · [L6-07](exercises/06-synchronization-puzzles.zh-CN.md#l6-07) · [L6-10](exercises/06-synchronization-puzzles.zh-CN.md#l6-10) · [L6-11](exercises/06-synchronization-puzzles.zh-CN.md#l6-11) · [L6-12](exercises/06-synchronization-puzzles.zh-CN.md#l6-12) · [L6-13](exercises/06-synchronization-puzzles.zh-CN.md#l6-13) · [L6-14](exercises/06-synchronization-puzzles.zh-CN.md#l6-14) · [L6-15](exercises/06-synchronization-puzzles.zh-CN.md#l6-15) · [L6-16](exercises/06-synchronization-puzzles.zh-CN.md#l6-16) · [L6-17](exercises/06-synchronization-puzzles.zh-CN.md#l6-17) · [L6-18](exercises/06-synchronization-puzzles.zh-CN.md#l6-18) · [L6-19](exercises/06-synchronization-puzzles.zh-CN.md#l6-19) · [L6-20](exercises/06-synchronization-puzzles.zh-CN.md#l6-20) · [L6-21](exercises/06-synchronization-puzzles.zh-CN.md#l6-21) · [L6-22](exercises/06-synchronization-puzzles.zh-CN.md#l6-22) · [L6-23](exercises/06-synchronization-puzzles.zh-CN.md#l6-23) · [L6-24](exercises/06-synchronization-puzzles.zh-CN.md#l6-24) · [L6-25](exercises/06-synchronization-puzzles.zh-CN.md#l6-25) · [L6-26](exercises/06-synchronization-puzzles.zh-CN.md#l6-26) · [L6-27](exercises/06-synchronization-puzzles.zh-CN.md#l6-27)

## 中文作者与面试题

### Tapir · Go 101 Quizzes

收录 Channel 1 的 select 推演。原页带程序、选项与运行入口，可先独立推演再揭晓输出。 [来源入口](https://go101.org/quizzes/101.html)

**关联练习（1）**　[L1-14](exercises/01-goroutines-and-channels.zh-CN.md#l1-14)

### lifei6671 · interview-go

收录交替打印、并发 IP 限制、Wait 超时、多协程检索和关闭 channel 等原仓库题目。Q015 转载的小测按原作者鸟窝归档。 [来源入口](https://github.com/lifei6671/interview-go)

**关联练习（5）**　[L1-05](exercises/01-goroutines-and-channels.zh-CN.md#l1-05) · [L1-11](exercises/01-goroutines-and-channels.zh-CN.md#l1-11) · [L4-11](exercises/04-cancellation-and-limits.zh-CN.md#l4-11) · [L4-15](exercises/04-cancellation-and-limits.zh-CN.md#l4-15) · [L4-22](exercises/04-cancellation-and-limits.zh-CN.md#l4-22)

### 鸟窝 · Go 并发编程小测验

逐题核对该文公开的 12 个小测，保留作者的编号 1–11 和 13。涉及循环捕获的旧题，验收同时考虑模块语言版本。 [来源入口](https://colobu.com/2019/04/28/go-concurrency-quizzes/)

**关联练习（11）**　[L2-06](exercises/02-shared-state.zh-CN.md#l2-06) · [L5-01](exercises/05-debugging-and-measurement.zh-CN.md#l5-01) · [L5-02](exercises/05-debugging-and-measurement.zh-CN.md#l5-02) · [L5-03](exercises/05-debugging-and-measurement.zh-CN.md#l5-03) · [L5-04](exercises/05-debugging-and-measurement.zh-CN.md#l5-04) · [L5-05](exercises/05-debugging-and-measurement.zh-CN.md#l5-05) · [L5-06](exercises/05-debugging-and-measurement.zh-CN.md#l5-06) · [L5-09](exercises/05-debugging-and-measurement.zh-CN.md#l5-09) · [L5-11](exercises/05-debugging-and-measurement.zh-CN.md#l5-11) · [L5-12](exercises/05-debugging-and-measurement.zh-CN.md#l5-12) · [L5-18](exercises/05-debugging-and-measurement.zh-CN.md#l5-18)

### 鸟窝 · 深入 Go 并发编程研讨课

将作者研讨课的哲学家、H₂O、FizzBuzz 三个 Go 例程关联到相应经典题，可用来对照 Go API 和测试写法。 [来源入口](https://github.com/smallnest/dive-to-gosync-workshop)

**关联练习（3）**　[L3-16](exercises/03-pipelines-and-workers.zh-CN.md#l3-16) · [L6-10](exercises/06-synchronization-puzzles.zh-CN.md#l6-10) · [L6-11](exercises/06-synchronization-puzzles.zh-CN.md#l6-11)

### 李文周 · Go 语言基础之并发

定位到 goroutine 部分关于循环变量的代码推演，配合模块 go 指令区分新旧语义。 [来源入口](https://liwenzhou.com/posts/go/concurrence/)

**关联练习（1）**　[L5-01](exercises/05-debugging-and-measurement.zh-CN.md#l5-01)

## 本次核对

最初整理题源目录时核对了 181 个题号的任务、验收条件与出处，以及当时的 394 处站内跳转。306 个不同的外部地址中，210 个 GitHub 文件、目录或行号链接按 17 个固定提交核对，其余 96 个地址核对了公开页面与对应锚点。题源核对日期为 2026-12-03。现在每道题卡另有本地 TDD 练习入口。

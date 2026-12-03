# L2　共享状态与同步

[总目录](../README.zh-CN.md) · [上一层](01-goroutines-and-channels.zh-CN.md) · [下一层](03-pipelines-and-workers.zh-CN.md) · [题源索引](../SOURCES.zh-CN.md) · [English](02-shared-state.md)

**先修**　能等待一组 goroutine 结束，并说清 channel 由谁关闭。

**通关标准**　能为一组共享数据选定保护方式，并说明检查、修改和对外回复各自在何时发生。

**先做这 4 题**　[并发计数器](#l2-01) → [账户开立、存取与销户](#l2-08) → [可关闭的 FIFO 队列](#l2-14) → [由一个 goroutine 管理账户](#l2-18)

## 保护共享状态

<a id="l2-01"></a>

### L2-01　并发计数器

给计数器提供 Inc 和 Value，使用互斥锁，允许许多 goroutine 同时访问。

**验收**　启动 100 个调用者，各加 100 次。等它们结束后读数为 10000，并通过竞态检测。

[打开本地 TDD 练习](../practice/l2-01/README.zh-CN.md)

[Learn Go with Tests · sync](https://github.com/quii/learn-go-with-tests/blob/592e9f747e9e851af40eb0a5cb0ac4fe86ef18a6/sync.md) · [Golings · concurrent2](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/concurrent/concurrent2/main_test.go) · [Golings · sync1](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/sync/sync1/main_test.go) · [Hugo Cruz · 第 6 题](https://github.com/Hugo-cruz/golang-concurrency-exercises/blob/3f0ff5ee6de27a7f451af9975b655ca423cca4b2/README.md#L39)

<a id="l2-02"></a>

### L2-02　用原子操作累加

实现单个整数的并发加法和读取，所有访问保持同一种同步方式。

**验收**　让多个调用者同时加减已知数值，核对总和。另设读者循环取值，运行 -race。

[打开本地 TDD 练习](../practice/l2-02/README.zh-CN.md)

[Learnly · 04-sync/11-atomic](https://github.com/andcloudio/go-concurrency-exercises/blob/96592113a1f4a4c498e1efb60ddb2325d6ce2b3b/01-exercise/04-sync/11-atomic/main.go) · [Hugo Cruz · 第 7 题](https://github.com/Hugo-cruz/golang-concurrency-exercises/blob/3f0ff5ee6de27a7f451af9975b655ca423cca4b2/README.md#L43) · [Golings · sync3](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/sync/sync3/main_test.go) · [并发专项 · NewAtomicCounter](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/07_atomic.go#L41)

<a id="l2-03"></a>

### L2-03　只增不减的最大值

实现 UpdateMax。多个写者向同一对象提交候选值，读者随时能读取目前的最大值。

**验收**　先提交 9，再并发提交 2、15、12。最终为 15，同一读者连续观察到的值单调不减。

[打开本地 TDD 练习](../practice/l2-03/README.zh-CN.md)

[并发专项 · NewMaxTracker](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/07_atomic.go#L84)

<a id="l2-04"></a>

### L2-04　事件计数与独立快照

按键累计事件，Snapshot 返回一份可由调用者修改的计数表。

**验收**　同时更新两个键并取快照。修改旧快照不会改动内部计数，最终各键总数准确。

[打开本地 TDD 练习](../practice/l2-04/README.zh-CN.md)

[Go Concurrency Patterns · Stats](https://github.com/foadHoseyni/go-concurrency-patterns/blob/21c25244f544f2d5746cafbf840138fc78740ea1/syncx/ex1_stats.go)

<a id="l2-05"></a>

### L2-05　读多写少的缓存

给键值缓存实现并发 Get 和 Set，划定读锁、写锁各自保护的范围。

**验收**　多名读者读取同一键时均可完成。让写者并发替换值，读者只看到已写入的完整值。

[打开本地 TDD 练习](../practice/l2-05/README.zh-CN.md)

[并发专项 · NewCache](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/05_mutex.go#L71) · [Golings · safety1](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/goroutine_safety/safety1/main_test.go)

<a id="l2-06"></a>

### L2-06　使用 sync.Map 的零值

用 sync.Map 存取多个 goroutine 写入的键，并解释中文小测里调用 Len 的程序能否编译。

**验收**　覆盖键不存在、键被覆盖和删除后的读取。说明 Range 与一致快照的区别。

[打开本地 TDD 练习](../practice/l2-06/README.zh-CN.md)

[Golings · safety2](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/goroutine_safety/safety2/main_test.go) · [鸟窝小测 · 第 9 题](https://colobu.com/2019/04/28/go-concurrency-quizzes/#9-Map)

<a id="l2-07"></a>

### L2-07　并发读写的 I/O 用量表

给 io.Reader 和 io.Writer 加计量层，分别统计成功传输的字节数与调用次数。按 Go 题面的接口实现读取统计。

**验收**　一次短写返回 n<len(p) 时只累计 n。并发采样得到一致的统计值，读和写分开计数。

[打开本地 TDD 练习](../practice/l2-07/README.zh-CN.md)

[Exercism Go · paasio](https://github.com/exercism/go/tree/2f585bfb2d747b57b1031585de881d36902fd635/exercises/practice/paasio)

<a id="l2-08"></a>

### L2-08　账户开立、存取与销户

让多个调用者共享一个账户。提交取款时把余额检查和扣款作为一次操作，并处理同时销户的情形。

**验收**　余额 100，两个调用者各取 80，只能有一个成功。关闭后再次访问按接口报告失败。

[打开本地 TDD 练习](../practice/l2-08/README.zh-CN.md)

[Exercism Go · bank-account](https://github.com/exercism/go/tree/2f585bfb2d747b57b1031585de881d36902fd635/exercises/practice/bank-account)

<a id="l2-09"></a>

### L2-09　双账户转账

实现 Transfer，并保持每次转账对两个账户的修改一致。让 A→B 和 B→A 的转账同时发生。

**验收**　余额不足时两边均无变化。反复对转后余额总和守恒，全部调用都能结束。

[打开本地 TDD 练习](../practice/l2-09/README.zh-CN.md)

[并发专项 · Transfer](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/05_mutex.go#L132)

## 初始化与条件等待

<a id="l2-10"></a>

### L2-10　首次使用才构建查找表

GoPL 9.2 要求延迟初始化 PopCount 查找表。再用 OnceValue 缓存一份平方根表，对照调用者拿到的结果。

**验收**　首批并发查询只触发一次建表。覆盖 PopCount(0)、PopCount(255)，并抽查平方根表中的 1000。

[打开本地 TDD 练习](../practice/l2-10/README.zh-CN.md)

[GoPL 9.2 · 配套示例](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch2/popcount) · [Learning Go 12 章第 3 题](https://github.com/learning-go-book-2e/ch12/blob/08720ea422a3c0f0076ed6efc11147687f47163d/exercise_solutions/ex3/main.go)

<a id="l2-11"></a>

### L2-11　记住初始化失败

实现 Lazy.Get，让首次载入产生的值与错误一起被后续调用复用。

**验收**　并发调用 100 次，载入函数仅执行一次。换成首次失败的载入器，所有调用得到同一错误。

[打开本地 TDD 练习](../practice/l2-11/README.zh-CN.md)

[Go Concurrency Patterns · Lazy](https://github.com/foadHoseyni/go-concurrency-patterns/blob/21c25244f544f2d5746cafbf840138fc78740ea1/syncx/ex2_once.go) · [Golings · sync2](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/sync/sync2/main_test.go)

<a id="l2-12"></a>

### L2-12　条件满足再提款

存款者每次加 10，提款者每次需要 50。让提款者在余额不足时等待，并在醒来后重新判断。

**验收**　从 0 开始，四次存入后提款仍未完成，第五次之后完成。多名提款者竞争时余额始终非负。

[打开本地 TDD 练习](../practice/l2-12/README.zh-CN.md)

[Cutajar 5.1 · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter5/exercise5.1/stingyspendysignalon50.go)

<a id="l2-13"></a>

### L2-13　唤醒所有等待者

多个 goroutine 等待配置数据出现。用条件变量通知它们读取同一次更新，并处理晚到的读者。

**验收**　更新前先挂起三个读者，更新后三者都读到完整数据。后来加入的读者也能继续。

[打开本地 TDD 练习](../practice/l2-13/README.zh-CN.md)

[Learnly · 04-sync/22-cond](https://github.com/andcloudio/go-concurrency-exercises/blob/96592113a1f4a4c498e1efb60ddb2325d6ce2b3b/01-exercise/04-sync/22-cond/main.go)

<a id="l2-14"></a>

### L2-14　可关闭的 FIFO 队列

用 sync.Cond 实现 Push、Pop、Close。队列为空时 Pop 等待，关闭后先取尽剩余数据，再报告关闭。

**验收**　两个读者在空队列等待时关闭，二者都醒来。另测带积压的数据、重复关闭以及关闭后写入。

[打开本地 TDD 练习](../practice/l2-14/README.zh-CN.md)

[Go Concurrency Patterns · Queue](https://github.com/foadHoseyni/go-concurrency-patterns/blob/21c25244f544f2d5746cafbf840138fc78740ea1/syncx/ex8_cond.go)

<a id="l2-15"></a>

### L2-15　有容量上限的阻塞队列

实现入队、出队和大小查询。队列已满时等待空位，队列为空时等待元素。用 Go 重做平台的并发接口。

**验收**　容量设为 1。在第二次入队处暂停，取走第一项后第二项才能进入，再检查 FIFO 顺序。

[打开本地 TDD 练习](../practice/l2-15/README.zh-CN.md)

[力扣 1188 · Go 移植（会员题）](https://leetcode.cn/problems/design-bounded-blocking-queue/) · [信号量谜题 · Producer-consumer with a finite buffer](https://allendowney.github.io/LittleBookOfSemaphores/sections/producer-consumer-with-a-finite-buffer.html) · [并发专项 · NewBoundedQueue](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/06_once_cond.go#L123)

<a id="l2-16"></a>

### L2-16　一次性集合点

实现 N 方屏障，每个参与者到达后等待，直到本轮所有人都已就位。

**验收**　N=1 能立刻继续。N=3 时让第三个参与者延迟，最先两人都不能提前越过屏障。

[打开本地 TDD 练习](../practice/l2-16/README.zh-CN.md)

[信号量谜题 · Barrier](https://allendowney.github.io/LittleBookOfSemaphores/sections/barrier.html) · [并发专项 · NewBarrier](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/06_once_cond.go#L163)

<a id="l2-17"></a>

### L2-17　尝试等任务组清空

给自制等待组增加 TryWait，用布尔结果表达此刻任务是否全部完成，同时保留阻塞式 Wait。

**验收**　新建时 TryWait 为真，登记两项后为假，第一次 Done 后仍为假，最后一次 Done 后为真。

[打开本地 TDD 练习](../practice/l2-17/README.zh-CN.md)

[Cutajar 6.2 · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter6/exercise6.2/waitgrptrywait.go)

## 用消息表示所有权

<a id="l2-18"></a>

### L2-18　由一个 goroutine 管理账户

GoPL 9.1 的账户由专属 goroutine 保管余额。扩展 Withdraw，让并发提款者分别收到自己的成功或失败结果。

**验收**　同时发出不同金额的请求，每份回复都归还对应调用者。拒绝提款后余额不变。

[打开本地 TDD 练习](../practice/l2-18/README.zh-CN.md)

[GoPL 9.1 · 配套示例](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch9/bank1)

<a id="l2-19"></a>

### L2-19　卡车还有多少货位

为一组卡车实现 Load、Free 和 Close。由一个 goroutine 独占状态，各调用者通过带回复地址的消息请求操作。

**验收**　满载或未知车辆按约定报错。关闭两次都能返回，关闭后的查询不会一直等回复。

[打开本地 TDD 练习](../practice/l2-19/README.zh-CN.md)

[Go Concurrency Patterns · Tracker](https://github.com/foadHoseyni/go-concurrency-patterns/blob/21c25244f544f2d5746cafbf840138fc78740ea1/conc/ex8_actor.go)

<a id="l2-20"></a>

### L2-20　两端排队配成舞伴

用两个等待队列配对领舞与跟舞。每人只能入场一次，缺少另一种角色时等待。

**验收**　先来三名领舞，再来两名跟舞，只能形成两对。补齐最后一名后所有人离开等待区。

[打开本地 TDD 练习](../practice/l2-20/README.zh-CN.md)

[信号量谜题 · Queue](https://allendowney.github.io/LittleBookOfSemaphores/sections/queue.html)

<a id="l2-21"></a>

### L2-21　零、奇数与偶数轮流打印

让三个 goroutine 各负责零、奇数、偶数，只通过各自的回调输出。每个正整数前都要有一个零。

**验收**　n=4 的输出应为 01020304。再检查 n=1、奇数上界和启动顺序反转。

[打开本地 TDD 练习](../practice/l2-21/README.zh-CN.md)

[力扣 1116 · Go 移植](https://leetcode.cn/problems/print-zero-even-odd/)

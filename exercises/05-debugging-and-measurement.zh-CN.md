# L5　竞态、死锁、泄漏与性能测量

[总目录](../README.zh-CN.md) · [上一层](04-cancellation-and-limits.zh-CN.md) · [下一层](06-synchronization-puzzles.zh-CN.md) · [题源索引](../SOURCES.zh-CN.md) · [English](05-debugging-and-measurement.md)

**先修**　能设计取消路径，能为并发函数写基本测试。

**通关标准**　能用具体的交错顺序解释故障，拿出修复前后的测试、竞态报告、profile 或 benchmark 数据。

**先做这 5 题**　[循环变量属于哪一次迭代](#l5-01) → [等待组与满队列互等](#l5-07) → [无缓冲握手保证了哪次写](#l5-11) → [用虚拟时间测截止时刻](#l5-16) → [CPU 密集任务怎样切分](#l5-19)

## 先预测，再找出阻塞点

<a id="l5-01"></a>

### L5-01　循环变量属于哪一次迭代

先预测中文题中 goroutine 读取循环变量的结果，再给 main 增加明确等待。比较循环内用 := 声明与给外部变量赋值的写法。

**验收**　分别用 go.mod 的 go 1.21 和 go 1.22 语言版本做对照。解释哪些是调度顺序差异，哪些是共享同一变量造成的竞争。

[打开本地 TDD 练习](../practice/l5-01/README.zh-CN.md)

[李文周 · goroutine 练习题](https://liwenzhou.com/posts/go/concurrence/#%E7%BB%83%E4%B9%A0%E9%A2%98) · [鸟窝小测 · 第 13 题](https://colobu.com/2019/04/28/go-concurrency-quizzes/#13-goroutine)

<a id="l5-02"></a>

### L5-02　一个 nil channel，三种操作

推演对 nil channel 发送、接收和关闭时的行为，再分析 goroutine 启动时参数求值与随后赋值之间的关系。

**验收**　为两个原题分别标出会阻塞、会 panic 或可能存在竞态的语句。用初始化后传参的版本验证修复。

[打开本地 TDD 练习](../practice/l5-02/README.zh-CN.md)

[鸟窝小测 · 第 7 题](https://colobu.com/2019/04/28/go-concurrency-quizzes/#7-channel) · [鸟窝小测 · 第 8 题](https://colobu.com/2019/04/28/go-concurrency-quizzes/#8-channel)

<a id="l5-03"></a>

### L5-03　在调用链里重复加锁

沿 A→B→C 的调用链标注持有的 Mutex，找出 C 开始前谁有能力解锁。

**验收**　给出等待关系，重构临界区后 A、B、C 各执行一次，程序可返回。

[打开本地 TDD 练习](../practice/l5-03/README.zh-CN.md)

[鸟窝小测 · 第 1 题](https://colobu.com/2019/04/28/go-concurrency-quizzes/#1-Mutex) · [并发专项 · FixMutexRecursive](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/14_deadlocks.go#L132)

<a id="l5-04"></a>

### L5-04　读锁重入时遇到写者

一个读者持着 RLock 调用另一段会再次 RLock 的代码，同时有写者排队。分析该执行顺序。

**验收**　用 channel 控制先后，说明哪三次操作形成等待，再使读写两条路径都完成。

[打开本地 TDD 练习](../practice/l5-04/README.zh-CN.md)

[鸟窝小测 · 第 2 题](https://colobu.com/2019/04/28/go-concurrency-quizzes/#2-RWMutex)

<a id="l5-05"></a>

### L5-05　复制已经加锁的结构体

阅读包含计数器和嵌入 Mutex 的结构体，预测按值复制后再 Lock 的结果。

**验收**　说明两个值各自携带什么锁状态。修正后运行 go vet，且调用方操作的是同一个受保护对象。

[打开本地 TDD 练习](../practice/l5-05/README.zh-CN.md)

[鸟窝小测 · 第 5 题](https://colobu.com/2019/04/28/go-concurrency-quizzes/#5-Mutex)

<a id="l5-06"></a>

### L5-06　WaitGroup 跨轮复用

检查 Done 后重新 Add 与前一轮 Wait 返回的先后关系，构造两轮任务重叠的例子。

**验收**　画出一条违反复用条件的执行顺序。修复后，一轮尚未完全结束时下一轮不会误用同一个计数。

[打开本地 TDD 练习](../practice/l5-06/README.zh-CN.md)

[鸟窝小测 · 第 3 题](https://colobu.com/2019/04/28/go-concurrency-quizzes/#3-Waitgroup) · [并发专项 · WaitGroupReuse](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/04_waitgroup.go#L87)

<a id="l5-07"></a>

### L5-07　等待组与满队列互等

让 worker 向无缓冲或小容量结果队列发送，主程序先 Wait 再接收。用等待关系解释为何在某些容量下会卡住。

**验收**　分别测试容量 0、1 和小于任务数的情况。修复后读到所有结果，每个 worker 都能结束。

[打开本地 TDD 练习](../practice/l5-07/README.zh-CN.md)

[并发专项 · FixChannelWaitGroup](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/14_deadlocks.go#L206) · [Hugo Cruz · 第 9 题](https://github.com/Hugo-cruz/golang-concurrency-exercises/blob/3f0ff5ee6de27a7f451af9975b655ca423cca4b2/README.md#L51)

## 数据竞争与可见性

<a id="l5-08"></a>

### L5-08　切片并发 append 丢了什么

给多个 goroutine 共同追加的切片定位竞态，检查底层数组和切片头分别由谁修改。

**验收**　给每项分配独立编号，修复后逐一核对集合与数量。在所有 worker 跑起来的测试上执行 -race。

[打开本地 TDD 练习](../practice/l5-08/README.zh-CN.md)

[Ardan Labs · data_race 1](https://github.com/ardanlabs/gotraining/blob/b906d60a4f9174d4953f258c849fa8e881a142e6/topics/go/concurrency/data_race/exercises/template1/template1.go) · [并发专项 · RaceSliceFix](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/13_race_conditions.go#L68)

<a id="l5-09"></a>

### L5-09　只锁写入的 map

审查自制 Map 的 Get、Put、Len。设计读者循环调用 Len、写者持续 Put 的测试。

**验收**　从报告指出两个冲突访问，修复后运行相同负载。最终 Len 与实际插入的不同键数一致。

[打开本地 TDD 练习](../practice/l5-09/README.zh-CN.md)

[鸟窝小测 · 第 11 题](https://colobu.com/2019/04/28/go-concurrency-quizzes/#11-%E8%87%AA%E5%AE%9A%E4%B9%89Map)

<a id="l5-10"></a>

### L5-10　两个工人领到同一编号

从 1 开始，多个 goroutine 寻找数组中下一个空槽并填入连续编号。把“查找空槽并占有它”作为整体检查。

**验收**　100 个调用者结束后，101 个位置包含完整的连续序列。用检测器覆盖查找、写入和主程序等待三个位置。

[打开本地 TDD 练习](../practice/l5-10/README.zh-CN.md)

[Cutajar 3.3 · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter3/exercise3.3/waitfornextnum.go) · [信号量谜题 · Mutex checker problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/mutex-checker-problem.html)

<a id="l5-11"></a>

### L5-11　无缓冲握手保证了哪次写

原题中工作方先修改变量再接收信号，主方完成发送才读变量。按 Go 内存模型画出事件先后。

**验收**　解释无缓冲版本的可见性，再把容量改成 1。指出原证明哪一条边消失，并用显式同步恢复保证。

[打开本地 TDD 练习](../practice/l5-11/README.zh-CN.md)

[鸟窝小测 · 第 10 题](https://colobu.com/2019/04/28/go-concurrency-quizzes/#10-happens-before) · [并发专项 · UnbufferedChannelOrder](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/19_memory_model.go#L138)

<a id="l5-12"></a>

### L5-12　双重检查能否发布完整对象

检查自制 Once 的标志、互斥锁与初始化函数的顺序。分别分析对标志的数据竞争和提前返回。

**验收**　用一个可暂停的初始化器，让第二个调用者到达。安全版本中，任何返回者看到的对象都已完全初始化。

[打开本地 TDD 练习](../practice/l5-12/README.zh-CN.md)

[鸟窝小测 · 第 4 题](https://colobu.com/2019/04/28/go-concurrency-quizzes/#4-%E5%8F%8C%E6%A3%80%E6%9F%A5%E5%AE%9E%E7%8E%B0%E5%8D%95%E4%BE%8B) · [并发专项 · SafePublish](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/19_memory_model.go#L314)

<a id="l5-13"></a>

### L5-13　意外共享的错误变量

从官方竞态检测文档的文件写入例子出发，找出两个 goroutine 对同一 err 的操作，重写各自的错误路径。

**验收**　在本机临时文件或假 writer 上触发两次写入。修复版仍能报告两边的错误，并通过 -race。

[打开本地 TDD 练习](../practice/l5-13/README.zh-CN.md)

[官方案例改编 · 竞态检测 · 错误变量](https://go.dev/doc/articles/race_detector#Accidentally_shared_variable)

<a id="l5-14"></a>

### L5-14　配置快照的原子替换

发布包含一组互相依赖字段的新配置，让读者每次取得一个完整版本。

**验收**　让写者在两套已知配置间交替发布，大量读取中不能出现两套字段混搭。旧快照也保持原值。

[打开本地 TDD 练习](../practice/l5-14/README.zh-CN.md)

[并发专项 · NewConfigStore](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/07_atomic.go#L134)

<a id="l5-15"></a>

### L5-15　识别被遗弃的发送者

对一组返回值的 goroutine 只读第一个结果，再停止消费，追踪其余发送者会停在哪里。

**验收**　让落败者在请求方返回后再完成，收集每个发送者的退出通知。覆盖取消发生在发送前、发送中两种情形。

[打开本地 TDD 练习](../practice/l5-15/README.zh-CN.md)

[并发专项 · FetchFirstSafe](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/15_goroutine_leaks.go#L82)

## 可重复的测试与性能测量

<a id="l5-16"></a>

### L5-16　用虚拟时间测截止时刻

在 testing/synctest.Test 中测试 context 的截止时间，用 Wait 等待已触发的异步工作稳定下来。

**验收**　推进至截止前 1 纳秒时 context 仍有效，再推进 1 纳秒后观察 DeadlineExceeded。适用 Go 1.25 及以上。

[打开本地 TDD 练习](../practice/l5-16/README.zh-CN.md)

[官方案例改编 · testing/synctest · 截止时间](https://go.dev/blog/testing-time#testing-with-synctest) · [Golings · synctest2](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/synctest/synctest2/main_test.go)

<a id="l5-17"></a>

### L5-17　验证“仍在等待”

给 io.Pipe 和 io.Copy 写测试。写方未关闭时复制应持续等待，关闭后结果应完整到达。

**验收**　用 synctest.Wait 在检查前等到可判定的静止点。写端关闭前断言复制尚未返回，关闭后核对字节和完成信号。适用 Go 1.25 及以上。

[打开本地 TDD 练习](../practice/l5-17/README.zh-CN.md)

[官方案例改编 · testing/synctest · io.Copy](https://go.dev/blog/testing-time#example-iocopy) · [Golings · synctest1](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/synctest/synctest1/main_test.go)

<a id="l5-18"></a>

### L5-18　不同大小的缓冲区共用 sync.Pool

检查偶发的大请求和频繁的小请求共同复用 bytes.Buffer 会怎样。为大对象设置单独的归还策略。

**验收**　用有界的大小和固定请求序列比较两版，用 benchmark 或内存 profile 记录结果。测试允许 Pool 丢弃缓存项。

[打开本地 TDD 练习](../practice/l5-18/README.zh-CN.md)

[鸟窝小测 · 第 6 题](https://colobu.com/2019/04/28/go-concurrency-quizzes/#6-Pool) · [并发专项 · NewSizedBufferPool](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/16_sync_pool.go#L78)

<a id="l5-19"></a>

### L5-19　CPU 密集任务怎样切分

GoPL 8.5 将 Mandelbrot 图像的计算按行或区域分给 worker。练习 9.6 继续改变 GOMAXPROCS。

**验收**　逐像素核对串并行输出。在固定图像尺寸下分别改变 worker 数和 GOMAXPROCS，记录耗时与机器配置。

[打开本地 TDD 练习](../practice/l5-19/README.zh-CN.md)

[GoPL 8.5 · 配套示例](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch3/mandelbrot) · [GoPL 9.6 · 配套示例](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch3/mandelbrot)

<a id="l5-20"></a>

### L5-20　消息经过 N 级要多久

GoPL 9.4 要求构建任意长度的 goroutine 流水线，测量单个值经过全部阶段的时间和资源开销。

**验收**　在预设内存预算内递增级数。分别记录建链开销、一次传递耗时和释放后的状态。

[打开本地 TDD 练习](../practice/l5-20/README.zh-CN.md)

[GoPL 9.4 · 配套示例](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch8/pipeline3)

<a id="l5-21"></a>

### L5-21　两个无缓冲通道的吞吐量

GoPL 9.5 中两端通过两个无缓冲 channel 不断交换 ping 和 pong。编写可重复的基准。

**验收**　固定交换次数，明确一次往返对应几次通信。分别报告往返耗时与每秒收发次数。

[打开本地 TDD 练习](../practice/l5-21/README.zh-CN.md)

[GoPL 9.5 · 配套示例](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch8/pipeline1)

<a id="l5-22"></a>

### L5-22　矩阵乘法的并行收益

比较顺序矩阵乘法与按行并行版本，再用 WaitGroup 管理每行何时完成。

**验收**　使用相同输入校验每个单元格。分别测小矩阵和较大矩阵，并解释启动及等待成本占比为何不同。

[打开本地 TDD 练习](../practice/l5-22/README.zh-CN.md)

[Cutajar 6.3（并行） · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter6/exercise6.3multi/matrixmultiplytime.go) · [Cutajar 6.3（串行） · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter6/exercise6.3single/matrixmultiplytime.go) · [Cutajar 6.4 · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter6/exercise6.4/matrixmultiplywg.go)

<a id="l5-23"></a>

### L5-23　多把锁的获取次序

多个更新请求要同时修改一组玩家分数。相同玩家可能出现在不同请求中，且请求给出的次序不同。

**验收**　用 [A,B] 和 [B,A] 并发更新。解释原始死锁条件，修复后两份更新均生效且无部分提交。

[打开本地 TDD 练习](../practice/l5-23/README.zh-CN.md)

[Cutajar 11.1 · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter11/exercise11.1/scoreupdate.go)

<a id="l5-24"></a>

### L5-24　排查共享倒计时

读者显示剩余秒数，后台 goroutine 对同一变量递减。找出读写之间缺失的同步。

**验收**　改用测试可控制的节拍驱动，观察到合法的倒计时并最终结束。对读取和递减都运行竞态检测。

[打开本地 TDD 练习](../practice/l5-24/README.zh-CN.md)

[Cutajar 4.1 · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter4/exercise4.1/countdown.go)

<a id="l5-25"></a>

### L5-25　用阻塞采样定位慢消费者

从官方诊断文档改编。让多个生产者向慢消费者发消息，采集 block profile 并定位累计等待最多的调用点。

**验收**　在同一负载下比较两种消费速度，保存对应函数和等待样本。解释 profile 中累计的等待时间为何可能超过墙钟耗时。

[打开本地 TDD 练习](../practice/l5-25/README.zh-CN.md)

[官方案例改编 · Diagnostics · Profiling](https://go.dev/doc/diagnostics#profiling)

<a id="l5-26"></a>

### L5-26　用执行跟踪还原一次停顿

从 Go 执行跟踪案例改编。记录小型工作池的一次运行，让一个任务受 channel 控制停住再继续。

**验收**　在 trace 中定位该 goroutine 的阻塞和唤醒，以及使它可运行的事件。用事件顺序解释停顿。

[打开本地 TDD 练习](../practice/l5-26/README.zh-CN.md)

[官方案例改编 · Diagnostics · Execution tracer](https://go.dev/doc/diagnostics#execution-tracer)

<a id="l5-27"></a>

### L5-27　让并发 map 的测试覆盖交错

编写可重复运行的压力测试，安排同键争用、不同键并行和读写交错，保留可核对的最终账本。

**验收**　测试在 -race 下完成。对能够确定先后的操作检查最终值，对没有指定先后的操作只断言必然成立的性质。

[打开本地 TDD 练习](../practice/l5-27/README.zh-CN.md)

[并发专项 · TestConcurrentMapStress](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/21_testing_concurrency.go#L231)

# L4　取消、超时、限流与背压

[总目录](../README.zh-CN.md) · [上一层](03-pipelines-and-workers.zh-CN.md) · [下一层](05-debugging-and-measurement.zh-CN.md) · [题源索引](../SOURCES.zh-CN.md) · [English](04-cancellation-and-limits.md)

**先修**　能实现工作池、汇合多个输入，并定位发送和接收的阻塞点。

**通关标准**　能分别约束在途数量、每秒启动次数和总耗时。调用者提前离开时，仍能交代每个 goroutine 的去向。

**先做这 5 题**　[取消一个被阻塞的生成器](#l4-03) → [首个错误取消同组任务](#l4-14) → [限制同时在途的任务](#l4-18) → [带突发容量的令牌桶](#l4-21) → [按数量或等待时间攒批](#l4-25)

## 超时、取消与错误传播

<a id="l4-01"></a>

### L4-01　给接收操作加期限

实现带超时的接收，再写一个连续接收直到绝对截止时间的版本。

**验收**　分别测试立刻有值、始终无值和持续来值三种情况。持续来值不会把整个操作的截止时间不断向后推。

[打开本地 TDD 练习](../practice/l4-01/README.zh-CN.md)

[Golings · select2](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/select/select2/main_test.go) · [并发专项 · ReceiveWithDeadline](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/03_select.go#L78) · [Cutajar 8.2 · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter8/exercise8.2/stopreadingafter.go)

<a id="l4-02"></a>

### L4-02　整场限时的命令行测验

读取题目并依次接收答案。用户确认开始后才给整场测验计时，时间用尽就报告已答对的题数。

**验收**　用可控制的输入源一直不写最后一个答案，照样能得到成绩。提前答完也能正常结束。

[打开本地 TDD 练习](../practice/l4-02/README.zh-CN.md)

[Gophercises · Quiz Game 第 2 部分](https://github.com/gophercises/quiz/blob/82fe91a9fa4711f2c3f751fd66b2b94fd8894d0e/README.md#part-2)

<a id="l4-03"></a>

### L4-03　取消一个被阻塞的生成器

让生成器返回消息流，调用方拿到所需数据后取消。然后把生成与平方两级都改成感知 context。

**验收**　消费五项后停止读取并取消。再覆盖下游从未读取的情形，两级均发出退出信号。

[打开本地 TDD 练习](../practice/l4-03/README.zh-CN.md)

[Go Concurrency Patterns · Generate / Square](https://github.com/foadHoseyni/go-concurrency-patterns/blob/21c25244f544f2d5746cafbf840138fc78740ea1/conc/ex2_pipeline.go) · [Go Concurrency Quizzes · square](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Context-Aware%20Generator%20and%20Squarer%20Pipeline/README.md) · [Golings · context1](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/context/context1/main_test.go) · [Hugo Cruz · 第 8 题](https://github.com/Hugo-cruz/golang-concurrency-exercises/blob/3f0ff5ee6de27a7f451af9975b655ca423cca4b2/README.md#L47)

<a id="l4-04"></a>

### L4-04　通用的可取消中继

实现 orDone，把任意输入转给调用方。输入端不来数据或输出端一直没人接时都能响应取消。

**验收**　分别让中继卡在读取和发送处再取消，输出均关闭。输入自然结束时已接收的数据正常转出。

[打开本地 TDD 练习](../practice/l4-04/README.zh-CN.md)

[Go Concurrency Quizzes · relay](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Channel%20Relay%20with%20Context%20Cancellation/README.md)

<a id="l4-05"></a>

### L4-05　多个结束信号合成一个

接受若干 channel，只要其中一个可读或关闭，就关闭聚合输出。明确空列表和单输入的行为。

**验收**　从十个输入中只触发最后一个，等待方仍被唤醒。其余输入永远不触发也能释放内部等待者。

[打开本地 TDD 练习](../practice/l4-05/README.zh-CN.md)

[Go Concurrency Quizzes · or-channel](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/%3Cor%3E%20%E2%80%93%20Early%20Exit%20Channel%20from%20Many/README.md)

<a id="l4-06"></a>

### L4-06　从无限流只取 n 项

实现 repeatFn 和 take。前者按需调用函数，后者最多交付 n 项，调用方负责结束剩余工作。

**验收**　n=0 立即结束。n=3 正好读到三项，显式取消后生产者退出。

[打开本地 TDD 练习](../practice/l4-06/README.zh-CN.md)

[Go Concurrency Quizzes · repeat](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/repeatFn%20and%20take%20with%20Context%20Cancellation/README.md)

<a id="l4-07"></a>

### L4-07　多生产者收到统一停机信号

多个生产者向同一管道连续写入。协调者广播取消，等所有生产者完成各自的清理，再关闭出口。

**验收**　让一个生产者故意晚退出。消费者能读完已交付的值，最后一个清理完成前出口保持开启。

[打开本地 TDD 练习](../practice/l4-07/README.zh-CN.md)

[Go Concurrency Quizzes · shutdown](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Coordinated%20Producer%20Shutdown%20with%20Context%20and%20WaitGroup/README.md)

<a id="l4-08"></a>

### L4-08　让现成函数超时返回

把一个不接受 context 的函数包成限时调用。说明调用方先返回时，底层工作如何结束。

**验收**　先触发超时，再让底层函数返回，确认包装层没有遗留被发送结果卡住的 goroutine。另测底层先完成。

[打开本地 TDD 练习](../practice/l4-08/README.zh-CN.md)

[Go Concurrency Patterns · WithTimeout](https://github.com/foadHoseyni/go-concurrency-patterns/blob/21c25244f544f2d5746cafbf840138fc78740ea1/conc/ex4_timeout.go) · [Go Concurrency Quizzes · timeout](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Running%20a%20Task%20with%20Context%20Timeout/README.md)

<a id="l4-09"></a>

### L4-09　把取消传到请求的最深处

编写调用慢存储的 HTTP handler，将请求的 context 交给存储。使存储能主动放弃工作。

**验收**　用假存储报告开始和退出。客户端取消后收到退出通知，handler 不再向响应写入过期数据。

[打开本地 TDD 练习](../practice/l4-09/README.zh-CN.md)

[Learn Go with Tests · context](https://github.com/quii/learn-go-with-tests/blob/592e9f747e9e851af40eb0a5cb0ac4fe86ef18a6/context.md) · [Golings · context2](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/context/context2/main_test.go)

<a id="l4-10"></a>

### L4-10　在调用链内传递请求标识

用 context 传入请求 ID，让下游读取，约定缺少标识时的默认行为。

**验收**　同时启动携带不同 ID 的两个请求，日志始终对应自己的请求。未设置 ID 时得到约定的默认值。

[打开本地 TDD 练习](../practice/l4-10/README.zh-CN.md)

[Golings · context3](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/context/context3/main_test.go) · [并发专项 · WithRequestID](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/10_context.go#L152)

<a id="l4-11"></a>

### L4-11　分片查找，命中就停

把一个无序整数切片划分给多个 goroutine，同时监听总超时和命中信号。

**验收**　覆盖目标在末片、目标重复、全部查完未命中和仍在工作时到期。返回后有证据表明其他分片也已退出。

[打开本地 TDD 练习](../practice/l4-11/README.zh-CN.md)

[interview-go · Q017](https://github.com/lifei6671/interview-go/blob/ac017e269c91983889f4dbd392c6318435f4239f/question/q017.md) · [并发专项 · SearchWithCancel](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/10_context.go#L59)

<a id="l4-12"></a>

### L4-12　最先返回的镜像请求

并发访问多个镜像，取最先返回的结果并取消其余请求。另做双站点竞速，加上全局超时。

**验收**　用本机测试服务器人为阻塞慢端。快端返回后，慢端能观察到请求取消。两端都慢时得到超时。

[打开本地 TDD 练习](../practice/l4-12/README.zh-CN.md)

[GoPL 8.11 · 配套示例](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch1/fetchall) · [Learn Go with Tests · select](https://github.com/quii/learn-go-with-tests/blob/592e9f747e9e851af40eb0a5cb0ac4fe86ef18a6/select.md)

<a id="l4-13"></a>

### L4-13　每类搜索取最快副本

搜索分成若干类别，每类有可互相替代的副本。先在类内竞速，再收集各类结果。

**验收**　让不同类别的领先副本错开完成，相同类别最多贡献一份。在任一副本返回前取消时，每类得到带 context 错误的结果。再放行底层假搜索，检查其退出。

[打开本地 TDD 练习](../practice/l4-13/README.zh-CN.md)

[Go Concurrency Quizzes · search](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Concurrent%20Search%20with%20Early%20Results%20and%20Context%20Cancellation/README.md)

<a id="l4-14"></a>

### L4-14　首个错误取消同组任务

并发执行一组接受 context 的函数。有函数失败时通知其他任务，等待全体退出后返回首个错误。

**验收**　用一个任务返回指定错误，另一个任务等待取消并做清理。调用方拿到错误时，清理已经结束。

[打开本地 TDD 练习](../practice/l4-14/README.zh-CN.md)

[Go Concurrency Patterns · FirstError](https://github.com/foadHoseyni/go-concurrency-patterns/blob/21c25244f544f2d5746cafbf840138fc78740ea1/conc/ex5_firsterror.go) · [并发专项 · WithContext](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/17_errgroup.go#L73)

<a id="l4-15"></a>

### L4-15　给 WaitGroup 的等待加超时

包装 Wait，区分任务都完成和等待超时。另说明超时之后已登记任务的生命周期。

**验收**　分别让任务先于、晚于超时完成。第二种情况下最终显式放行任务，确认辅助等待者随之退出。

[打开本地 TDD 练习](../practice/l4-15/README.zh-CN.md)

[interview-go · Q013](https://github.com/lifei6671/interview-go/blob/ac017e269c91983889f4dbd392c6318435f4239f/question/q013.md)

<a id="l4-16"></a>

### L4-16　组队大厅的开局与超时

玩家达到人数门槛就一起开局，未到齐时可由超时事件让所有等待者离开。

**验收**　分别驱动最后一人先到和截止时间先到。每局所有玩家得到相同结论，最后到达与超时竞争时也只结算一次。

[打开本地 TDD 练习](../practice/l4-16/README.zh-CN.md)

[Cutajar 5.2 · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter5/exercise5.2/gamesynctimeout.go)

<a id="l4-17"></a>

### L4-17　能感知取消的 Reader

为 io.Reader 增加 context 检查，在下一次 Read 开始时阻止进一步读取，并保持底层返回的字节数和错误。

**验收**　在两次读取之间取消，第二次不再调用底层 Reader。用可控的阻塞 Reader 解释已经开始的一次 Read 能否被中断。

[打开本地 TDD 练习](../practice/l4-17/README.zh-CN.md)

[Learn Go with Tests · context-aware-reader](https://github.com/quii/learn-go-with-tests/blob/592e9f747e9e851af40eb0a5cb0ac4fe86ef18a6/context-aware-reader.md)

## 限流、背压与容量

<a id="l4-18"></a>

### L4-18　限制同时在途的任务

用可取消的信号量为下游调用设置并发上限 K，每个拿到许可的任务结束时归还许可。

**验收**　用阻塞任务把 K 个名额占满，取消第 K+1 个等待者。释放一个名额后新请求能取得它。

[打开本地 TDD 练习](../practice/l4-18/README.zh-CN.md)

[Go Concurrency Patterns · Semaphore](https://github.com/foadHoseyni/go-concurrency-patterns/blob/21c25244f544f2d5746cafbf840138fc78740ea1/syncx/ex3_semaphore.go) · [Go Concurrency Quizzes · sema](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Concurrent%20Task%20Execution%20with%20Semaphore%20Limiting/README.md) · [信号量谜题 · Multiplex](https://allendowney.github.io/LittleBookOfSemaphores/sections/multiplex.html)

<a id="l4-19"></a>

### L4-19　按任务权重分配许可

小任务和大任务一次需要不同数量的许可，实现成组获取与归还。

**验收**　容量 5，先取得 3，再申请 3 会等待。释放足够许可后一次取得全部，任一时刻持有量总和最多 5。

[打开本地 TDD 练习](../practice/l4-19/README.zh-CN.md)

[Cutajar 5.3 · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter5/exercise5.3/weightedsemaphore.go) · [并发专项 · NewWeightedSemaphore](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/12_semaphore.go#L146)

<a id="l4-20"></a>

### L4-20　限制爬虫启动频率

按 loong 原题限制抓取启动频率，每秒最多启动一次。允许先前的慢请求仍在执行。

**验收**　用假抓取器记录启动时刻。让一次抓取持续超过一个间隔，后续请求仍可按节奏启动。

[打开本地 TDD 练习](../practice/l4-20/README.zh-CN.md)

[loong · 0-limit-crawler](https://github.com/loong/go-concurrency-exercises/blob/39c1ab9b02c0cc21bd66ea1e31335c4bf4dd6708/0-limit-crawler/README.md)

<a id="l4-21"></a>

### L4-21　带突发容量的令牌桶

为调用方实现 Wait，桶初始填满，按固定间隔补充令牌，达到容量后停止积累。

**验收**　容量 3 时开头可连续通过三次。第四次需等待补充，等待时取消不会永久耗掉名额。

[打开本地 TDD 练习](../practice/l4-21/README.zh-CN.md)

[Go Concurrency Patterns · Limiter](https://github.com/foadHoseyni/go-concurrency-patterns/blob/21c25244f544f2d5746cafbf840138fc78740ea1/syncx/ex5_ratelimit.go) · [并发专项 · NewTokenBucket](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/11_rate_limiting.go#L74)

<a id="l4-22"></a>

### L4-22　按键限流

给不同客户端独立分配配额。再做中文变体，同一个 IP 在三分钟窗口内只能成功一次。

**验收**　让 100 个不同键各发起多次竞争，在同一窗口各成功一次。推进到下一窗口后可重新获准。

[打开本地 TDD 练习](../practice/l4-22/README.zh-CN.md)

[interview-go · Q011](https://github.com/lifei6671/interview-go/blob/ac017e269c91983889f4dbd392c6318435f4239f/question/q011.md) · [并发专项 · NewPerKeyLimiter](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/11_rate_limiting.go#L141)

<a id="l4-23"></a>

### L4-23　漏桶与过载

实现定速处理的有界队列。在短时间收到大量请求时，明确排队容量和溢出返回值。

**验收**　暂停出队并填满后，下一次提交按约定失败。恢复处理后队列按设定的节奏腾出容量。

[打开本地 TDD 练习](../practice/l4-23/README.zh-CN.md)

[并发专项 · NewLeakyBucket](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/11_rate_limiting.go#L170)

<a id="l4-24"></a>

### L4-24　允许等待或立即拒绝的缓冲

为同一 FIFO 提供 Put(ctx)、TryPut 和 Get(ctx)。满时前者等待，后者立即拒绝。

**验收**　容量设为 1。让第二次 Put 等待，取消后原有值仍在。重新取出后下一次 TryPut 成功。

[打开本地 TDD 练习](../practice/l4-24/README.zh-CN.md)

[Go Concurrency Patterns · Buffer](https://github.com/foadHoseyni/go-concurrency-patterns/blob/21c25244f544f2d5746cafbf840138fc78740ea1/syncx/ex9_backpressure.go)

<a id="l4-25"></a>

### L4-25　按数量或等待时间攒批

满 size 项立即发送一批，从本批第一项开始计时，超时则发送不足一批的项目。

**验收**　测试满批、单项超时、输入关闭时冲刷尾批和空闲不发空批。不同批次的数据彼此独立。

[打开本地 TDD 练习](../practice/l4-25/README.zh-CN.md)

[Go Concurrency Patterns · Batch](https://github.com/foadHoseyni/go-concurrency-patterns/blob/21c25244f544f2d5746cafbf840138fc78740ea1/conc/ex7_batch.go)

<a id="l4-26"></a>

### L4-26　免费用户的累计处理预算

先把单次免费处理限为 10 秒，再改为同一用户共享 10 秒预算，按各请求的实际处理时长求和。付费用户走独立路径。

**验收**　用可控时钟模拟先用 6 秒，再启动第二次处理只剩 4 秒。同一用户的并发请求无法重复花掉同一份余额。

[打开本地 TDD 练习](../practice/l4-26/README.zh-CN.md)

[loong · 3-limit-service-time](https://github.com/loong/go-concurrency-exercises/blob/39c1ab9b02c0cc21bd66ea1e31335c4bf4dd6708/3-limit-service-time/README.md)

<a id="l4-27"></a>

### L4-27　只拿前 100 个奇数

固定数量的 worker 持续产生候选数。主程序收齐 100 个奇数后通知所有 worker 停止。

**验收**　结果全为奇数且长度为 100。故意让一个 worker 正在尝试交付第 101 项，结束时它也能退出。

[打开本地 TDD 练习](../practice/l4-27/README.zh-CN.md)

[Ardan Labs · channels 4](https://github.com/ardanlabs/gotraining/blob/b906d60a4f9174d4953f258c849fa8e881a142e6/topics/go/concurrency/channels/exercises/template4/template4.go)

<a id="l4-28"></a>

### L4-28　有上限地执行并汇总全部错误

用 maxParallel 限制同时运行的函数，并保留每项失败。处理完所有已提交工作后再返回聚合错误。

**验收**　上限 2，令第一个和最后一个任务都失败。峰值最多 2，中间成功任务依旧运行，两项错误都可查询。

[打开本地 TDD 练习](../practice/l4-28/README.zh-CN.md)

[Go Concurrency Quizzes · bounded](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Controlled%20Parallel%20Execution%20with%20Error%20Aggregation/README.md)

<a id="l4-29"></a>

### L4-29　按任务上限重试

并发执行带各自重试次数的任务，记录每项的最终错误。等待和重新提交都要响应 context 取消。

**验收**　用一个首次失败、第二次成功的任务和一个始终失败的任务检查次数上限。取消后不再发起新的尝试。

[打开本地 TDD 练习](../practice/l4-29/README.zh-CN.md)

[并发专项 · RunWithRetry](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/17_errgroup.go#L253)

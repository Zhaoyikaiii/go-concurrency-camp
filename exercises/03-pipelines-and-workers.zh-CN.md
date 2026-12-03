# L3　流水线、扇入扇出与工作池

[总目录](../README.zh-CN.md) · [上一层](02-shared-state.zh-CN.md) · [下一层](04-cancellation-and-limits.zh-CN.md) · [题源索引](../SOURCES.zh-CN.md) · [English](03-pipelines-and-workers.md)

**先修**　能安全地通过 channel 交付结果，了解互斥和共享状态。

**通关标准**　能把任务分给多名处理者，处理空输入和乱序完成，并在所有阶段结束后交付完整结果。

**先做这 5 题**　[并行字母频率](#l3-06) → [整数流水线](#l3-07) → [多路汇入一个出口](#l3-09) → [固定数量的 worker](#l3-11) → [抓取带环的链接图](#l3-18)

## 拆分、汇合与顺序

<a id="l3-01"></a>

### L3-01　并发检查站点

把串行 CheckWebsites 改成并发调用注入的检查函数，返回 URL 到可用状态的映射。

**验收**　编写假的检查器，让一个站点等待另一个站点开始后才返回。最终映射包含两种状态。

[打开本地 TDD 练习](../practice/l3-01/README.zh-CN.md)

[Learn Go with Tests · concurrency](https://github.com/quii/learn-go-with-tests/blob/592e9f747e9e851af40eb0a5cb0ac4fe86ef18a6/concurrency.md) · [并发专项 · FetchAll](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/04_waitgroup.go#L53)

<a id="l3-02"></a>

### L3-02　按输入位置收结果

为每个 ID 并发调用 fetch，按原输入位置返回结果，保留重复 ID 的位置。

**验收**　输入 A、B、A，控制 B 最先完成，输出顺序仍对应 A、B、A。空输入也应返回。

[打开本地 TDD 练习](../practice/l3-02/README.zh-CN.md)

[Go Concurrency Patterns · FetchAll](https://github.com/foadHoseyni/go-concurrency-patterns/blob/21c25244f544f2d5746cafbf840138fc78740ea1/conc/ex1_fetchall.go) · [Cutajar 7.3 · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter7/exercise7.3/collectresults.go)

<a id="l3-03"></a>

### L3-03　让生产和消费重叠

把串行的模拟消息获取与处理拆成两个阶段，使消费者在生产者获取下一条消息时就能开始工作。

**验收**　人为暂停第二次获取，验证第一条已进入消费阶段。恢复后逐条对账，所有消息恰好被处理一次。

[打开本地 TDD 练习](../practice/l3-03/README.zh-CN.md)

[loong · 1-producer-consumer](https://github.com/loong/go-concurrency-exercises/blob/39c1ab9b02c0cc21bd66ea1e31335c4bf4dd6708/1-producer-consumer/README.md) · [信号量谜题 · Producer-consumer problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/producer-consumer-problem.html)

<a id="l3-04"></a>

### L3-04　并行读文件与查找文本

先实现多文件 cat，再给文件列表、单层目录和递归目录加入关键字搜索。用临时目录做输入。

**验收**　构造顶层匹配、子目录匹配和空文件三种情况。每个匹配路径只报告一次，返回时所有读取已完成。

[打开本地 TDD 练习](../practice/l3-04/README.zh-CN.md)

[Cutajar 2.1 · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter2/exercise2.1/catfiles.go) · [Cutajar 2.2 · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter2/exercise2.2/grepfiles.go) · [Cutajar 2.3 · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter2/exercise2.3/grepdir.go) · [Cutajar 2.4 · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter2/exercise2.4/grepdirrec.go)

<a id="l3-05"></a>

### L3-05　按名称查找并稳定输出路径

并行遍历目录，匹配文件名，等所有子目录完成后排序输出。

**验收**　在不同目录各放一个同名文件，另放一个仅内容匹配的文件。结果只有两个路径，每次顺序相同。

[打开本地 TDD 练习](../practice/l3-05/README.zh-CN.md)

[Cutajar 6.1 · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter6/exercise6.1/orderedfilesearch.go)

<a id="l3-06"></a>

### L3-06　并行字母频率

将多段文本拆给不同 goroutine，最后合并各自的频数。按 Go 题目的用例处理 Unicode、大小写及非字母。

**验收**　空列表和空字符串都能处理。用包含 ø、φ、本 的输入核对串行结果，并运行原题 benchmark。

[打开本地 TDD 练习](../practice/l3-06/README.zh-CN.md)

[Exercism Go · parallel-letter-frequency](https://github.com/exercism/go/tree/2f585bfb2d747b57b1031585de881d36902fd635/exercises/practice/parallel-letter-frequency) · [Cutajar 3.1 · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter3/exercise3.1/wordfrequency.go) · [Cutajar 4.4 · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter4/exercise4.4/wordfrequencymutex.go)

<a id="l3-07"></a>

### L3-07　整数流水线

串接生成、变换和归约三个阶段，先做平方求和，再换成筛选加映射。

**验收**　输入 1、2、3 时平方和为 14。加入只保留偶数的阶段后平方和为 4，空输入得到 0。

[打开本地 TDD 练习](../practice/l3-07/README.zh-CN.md)

[Learnly · 02-pipeline/01-pipeline](https://github.com/andcloudio/go-concurrency-exercises/blob/96592113a1f4a4c498e1efb60ddb2325d6ce2b3b/02-exercise/02-pipeline/01-pipeline/main.go) · [并发专项 · Filter](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/02_pipeline.go#L92) · [Golings · concpat3](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/concurrency_patterns/concpat3/main_test.go)

<a id="l3-08"></a>

### L3-08　把 n 个变换级串起来

编写 inc，使每一级读取输入流并对每个值加一。由调用方决定串几级。

**验收**　输入 0，通过 5 级得到 5，通过 0 级保留原值。送入多项后输出长度不变，能正常关闭。

[打开本地 TDD 练习](../practice/l3-08/README.zh-CN.md)

[Go Concurrency Quizzes · inc](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Channel%20Chaining%20with%20inc/README.md)

<a id="l3-09"></a>

### L3-09　多路汇入一个出口

实现 Merge，把任意多个输入 channel 的消息转发到一个输出。所有输入结束后才能关闭输出。

**验收**　一条输入为空并提前关闭，其余两条还能继续。核对带重复值的多重集，同时测试零个输入。

[打开本地 TDD 练习](../practice/l3-09/README.zh-CN.md)

[Go Concurrency Patterns · Merge](https://github.com/foadHoseyni/go-concurrency-patterns/blob/21c25244f544f2d5746cafbf840138fc78740ea1/conc/ex6_merge.go) · [Go Concurrency Quizzes · merge](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Merging%20Channels%20Concurrently/README.md) · [Golings · concpat2](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/concurrency_patterns/concpat2/main_test.go) · [Hugo Cruz · 第 3 题](https://github.com/Hugo-cruz/golang-concurrency-exercises/blob/3f0ff5ee6de27a7f451af9975b655ca423cca4b2/README.md#L27)

<a id="l3-10"></a>

### L3-10　扇出到不同速度的消费者

用不同策略把一个流分给多个输出。一种按轮次分发，一种交给当前就绪者。

**验收**　对轮转版本核对各路序列。对就绪版本暂停一个消费者，其余消费者还能取到工作。

[打开本地 TDD 练习](../practice/l3-10/README.zh-CN.md)

[并发专项 · FanOut](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/09_fan_out_fan_in.go#L34) · [并发专项 · FanOutFirstAvailable](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/09_fan_out_fan_in.go#L45)

<a id="l3-11"></a>

### L3-11　固定数量的 worker

只启动 W 个工作 goroutine，从同一个任务队列取作业，收齐后结束。实现按提交次序交付结果的进阶版。

**验收**　用门闩同时卡住 W 个任务，第 W+1 个尚未开始。放开后核对每个输入只处理一次，保序版逐项对齐。

[打开本地 TDD 练习](../practice/l3-11/README.zh-CN.md)

[Go Concurrency Patterns · Pool](https://github.com/foadHoseyni/go-concurrency-patterns/blob/21c25244f544f2d5746cafbf840138fc78740ea1/conc/ex3_pool.go) · [Go Concurrency Quizzes · pool](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Worker%20Pool%20with%20Goroutines%20and%20Channels/README.md) · [并发专项 · NewWorkerPool](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/08_worker_pool.go#L54) · [Golings · concpat1](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/concurrency_patterns/concpat1/main_test.go) · [Hugo Cruz · 第 4 题](https://github.com/Hugo-cruz/golang-concurrency-exercises/blob/3f0ff5ee6de27a7f451af9975b655ca423cca4b2/README.md#L31)

<a id="l3-12"></a>

### L3-12　分批并行计算

将输入划成定长批次。批内并行，等整批完成再启动下一批。

**验收**　5 个元素、批大小 2。暂停第一批的最后一项，第二批还没启动。放行后尾部单独一项也完成。

[打开本地 TDD 练习](../practice/l3-12/README.zh-CN.md)

[并发专项 · ProcessBatches](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/04_waitgroup.go#L71)

<a id="l3-13"></a>

### L3-13　聚合每个失败的任务

并发执行一组可能失败的下载。先实现等待全体后返回其中一个错误的版本，再收集全部错误。

**验收**　用三个假下载器制造两个不同错误。聚合版可用 errors.Is 分别匹配两者，全部成功时返回 nil。

[打开本地 TDD 练习](../practice/l3-13/README.zh-CN.md)

[Go Concurrency Quizzes · downloads](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Concurrent%20Downloads%20with%20Error%20Aggregation/README.md) · [Go Concurrency Quizzes · anyerror](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Concurrent%20Function%20Execution%20with%20Error%20Propagation/README.md) · [并发专项 · AllErrors](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/04_waitgroup.go#L117)

<a id="l3-14"></a>

### L3-14　带错误的数据流

让生成阶段产生正常值或单项错误，下游分别累计数值与错误条数。

**验收**　注入每隔固定项失败的输入，逐项核对总和与失败数。单项失败后仍能处理后续成功值。

[打开本地 TDD 练习](../practice/l3-14/README.zh-CN.md)

[并发专项 · GenerateWithError](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/02_pipeline.go#L141)

<a id="l3-15"></a>

### L3-15　四路排序后归并

将一组整数分成四份，由不同 goroutine 分别排序，最终归并成一个有序结果。

**验收**　长度不能被四整除、重复值、负数都保留。与对副本执行串行排序的结果逐项相等。

[打开本地 TDD 练习](../practice/l3-15/README.zh-CN.md)

[UCI · 模块 3](https://www.coursera.org/learn/golang-concurrency)

<a id="l3-16"></a>

### L3-16　四种角色输出 FizzBuzz

为普通数字、3 的倍数、5 的倍数和二者公倍数各建一个 goroutine，共同产生顺序输出。

**验收**　输入 16 得到恰好 16 项，第 15 项只出现一次且为 fizzbuzz。四种角色都运行后能退出。

[打开本地 TDD 练习](../practice/l3-16/README.zh-CN.md)

[力扣 1195 · Go 移植](https://leetcode.cn/problems/fizz-buzz-multithreaded/) · [鸟窝研讨课 · Go 例程](https://github.com/smallnest/dive-to-gosync-workshop/blob/1980cede07ea857df8a1845a08291f16deafbf53/7.orchestration/fizzbuzz1/fizzbuzz.go)

<a id="l3-17"></a>

### L3-17　多时区时钟墙

GoPL 8.1 要求让 clockwall 同时读取多个时钟服务器，把每个地区的时间更新到自己的显示位置。

**验收**　用本机三个端口模拟不同时区。暂停其中一个服务器，其他两个仍能持续更新，地区与读数始终对应。

[打开本地 TDD 练习](../practice/l3-17/README.zh-CN.md)

[GoPL 8.1 · 配套示例](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch8/clock2)

<a id="l3-18"></a>

### L3-18　抓取带环的链接图

将 Tour 提供的假 Fetcher 改为并发遍历，每个 URL 最多抓取一次。再按 GoPL 8.6 的要求实现以起点为 0 的最大跳数。

**验收**　图中加入自环、两条路径都能到达的节点，以及长短路径汇合点。核对请求次数和深度范围内的可达集合。

[打开本地 TDD 练习](../practice/l3-18/README.zh-CN.md)

[Go Tour · Web Crawler](https://go.dev/tour/concurrency/10) · [GoPL 8.6 · 配套示例](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch8/crawl2)

## 流的形状与消费速度

<a id="l3-19"></a>

### L3-19　合并两条有序流

把两个已经升序的 channel 合并为一条升序流。一个输入结束后继续输出另一个的尾部。

**验收**　输入 [1,4,4] 与 [2,4,9]，结果为 [1,2,4,4,4,9]。另测只有一边有数据。

[打开本地 TDD 练习](../practice/l3-19/README.zh-CN.md)

[Go Concurrency Quizzes · sorted](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Merging%20Two%20Sorted%20Channels/README.md)

<a id="l3-20"></a>

### L3-20　将同一条流复制两份

实现 tee，使每个输入分别出现在两个输出中。支持读者速度不同以及 context 取消。

**验收**　快慢两个读者最终收到相同序列。一个读者停住时取消，转发 goroutine 能退出。

[打开本地 TDD 练习](../practice/l3-20/README.zh-CN.md)

[Go Concurrency Quizzes · tee](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Duplicating%20a%20Stream%20with%20tee/README.md)

<a id="l3-21"></a>

### L3-21　展平 channel 的 channel

实现 bridge，按收到的内层流依次转发到同一出口。

**验收**　依次送入 [1,2]、空流、[3] 得到 [1,2,3]。在等待外层或内层时取消都能结束。

[打开本地 TDD 练习](../practice/l3-21/README.zh-CN.md)

[Go Concurrency Quizzes · bridge](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Flattening%20Streams%20of%20Streams%20with%20bridge/README.md)

<a id="l3-22"></a>

### L3-22　只显示最新温度

把高频传感器接到低频显示器。显示器就绪时取最近已接收的读数，中间样本可以跳过。

**验收**　先令中继接收 10、11、12，再放行显示器，看到 12。没有新样本时行为与约定一致。

[打开本地 TDD 练习](../practice/l3-22/README.zh-CN.md)

[Cutajar 8.1 · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter8/exercise8.1/latesttemp.go)

<a id="l3-23"></a>

### L3-23　只保留最近 N 项的环形缓冲

实现 write、read 和 close。空间用完时新写入覆盖最老的未读值，关闭后允许读完积压。

**验收**　容量 3，连续写 1 到 5 再关闭，依次读到 3、4、5，随后报告结束。

[打开本地 TDD 练习](../practice/l3-23/README.zh-CN.md)

[Go Concurrency Quizzes · ring](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Ring%20Buffer%20with%20Overwriting%20Writes/README.md)

<a id="l3-24"></a>

### L3-24　玩家退出后禁用该输入

同时监听四个玩家的动作流，玩家关闭流即离场。只剩一人时结束本局。

**验收**　让三个玩家按不同次序离开。每人只有一次离场事件，结束后一位玩家仍在场。

[打开本地 TDD 练习](../practice/l3-24/README.zh-CN.md)

[Cutajar 8.3 · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter8/exercise8.3/twoormore.go)

<a id="l3-25"></a>

### L3-25　流经过时旁路记录

写一个对外保持原元素类型的 Print 阶段，逐项记录并转发。再写只消费到结束的 Drain 作为终点。

**验收**　接入一个能记录调用的 writer，对照输入、日志、输出三者顺序。输入关闭或取消时终点返回。

[打开本地 TDD 练习](../practice/l3-25/README.zh-CN.md)

[Cutajar 9.3 · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter9/exercise9.3/printchannel.go) · [Cutajar 9.4 · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter9/exercise9.4/drain.go)

<a id="l3-26"></a>

### L3-26　生成平方数，遇到阈值停下

实现平方数生成器和按照谓词截断的 TakeUntil，把记录、消费与停止信号接成一条流水线。

**验收**　阈值 100 时收下 100，下一个平方数不进入输出。结束后每一级都有可观察的退出事件。

[打开本地 TDD 练习](../practice/l3-26/README.zh-CN.md)

[Cutajar 9.1 · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter9/exercise9.1/generatesquares.go) · [Cutajar 9.2 · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter9/exercise9.2/takeuntil.go) · [Cutajar 9.5 · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter9/exercise9.5/squaresuntil.go)

<a id="l3-27"></a>

### L3-27　并行映射再归约

将输入分给 N 个 worker 执行 map，再用给定函数从初始值累积成单个结果。

**验收**　把 1 到 4 先平方再求和，结果为 30。分别用 1 个、4 个 worker 和空输入核对。

[打开本地 TDD 练习](../practice/l3-27/README.zh-CN.md)

[并发专项 · MapReduce](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/09_fan_out_fan_in.go#L153)

<a id="l3-28"></a>

### L3-28　并发读取有序文件的前 m 行

每个 io.Reader 各给出一串已排序的行。并发读取，在全局字典序中取最前面 m 行。

**验收**　输入含空文件、重复行和不足 m 行的情况。结果等于全部排序后的前缀，取够后读者均能收尾。

[打开本地 TDD 练习](../practice/l3-28/README.zh-CN.md)

[Go Concurrency Quizzes · head](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Concurrent%20Sorted%20Head%20from%20Multiple%20Readers/README.md)

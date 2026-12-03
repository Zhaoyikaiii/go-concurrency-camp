# L1　goroutine 与 channel 入门

[总目录](../README.zh-CN.md) · [下一层](02-shared-state.zh-CN.md) · [题源索引](../SOURCES.zh-CN.md) · [English](01-goroutines-and-channels.md)

**先修**　能写函数、循环、切片，能运行一个 Go 程序。

**通关标准**　能用消息建立先后关系，区分缓冲、关闭和 nil，并让发送与接收双方都正常结束。

**先做这 4 题**　[用 channel 取回计算结果](#l1-02) → [乒乓传数](#l1-08) → [两个生产者共用出口](#l1-15) → [等价二叉树](#l1-17)

## 启动、等待与传值

<a id="l1-01"></a>

### L1-01　等两个计数器各自结束

启动两个 goroutine。一个从 0 数到 100，另一个从 100 数到 0，输出里标明各自的身份。让 main 等两个都完成。

**验收**　分别提取两组输出，各有 101 项且组内顺序正确。改变 GOMAXPROCS 后仍成立。

[打开本地 TDD 练习](../practice/l1-01/README.zh-CN.md)

[Ardan Labs · goroutines 1](https://github.com/ardanlabs/gotraining/blob/b906d60a4f9174d4953f258c849fa8e881a142e6/topics/go/concurrency/goroutines/exercises/template1/template1.go) · [Golings · concurrent1](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/concurrent/concurrent1/main_test.go) · [Hugo Cruz · 第 1 题](https://github.com/Hugo-cruz/golang-concurrency-exercises/blob/3f0ff5ee6de27a7f451af9975b655ca423cca4b2/README.md#L19)

<a id="l1-02"></a>

### L1-02　用 channel 取回计算结果

让子 goroutine 计算两个整数的和，通过无缓冲 channel 交给调用方。

**验收**　输入 1 和 2 得到 3。调换收发双方启动的先后也能结束。

[打开本地 TDD 练习](../practice/l1-02/README.zh-CN.md)

[Learnly · 02-channel/01-channel](https://github.com/andcloudio/go-concurrency-exercises/blob/96592113a1f4a4c498e1efb60ddb2325d6ce2b3b/01-exercise/02-channel/01-channel/main.go) · [Hugo Cruz · 第 2 题](https://github.com/Hugo-cruz/golang-concurrency-exercises/blob/3f0ff5ee6de27a7f451af9975b655ca423cca4b2/README.md#L23)

<a id="l1-03"></a>

### L1-03　从 0 发到 5，然后收尾

生产者依次发送六个数，消费者用 range 接收。再把输入换成空切片。

**验收**　非空输入得到 0 到 5 各一次。两种输入下消费者都能自行结束。

[打开本地 TDD 练习](../practice/l1-03/README.zh-CN.md)

[Learnly · 02-channel/02-channel](https://github.com/andcloudio/go-concurrency-exercises/blob/96592113a1f4a4c498e1efb60ddb2325d6ce2b3b/01-exercise/02-channel/02-channel/main.go) · [Golings · concurrent3](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/concurrent/concurrent3/main_test.go) · [并发专项 · RangeOverChannel](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/01_channel_semantics.go#L84)

<a id="l1-04"></a>

### L1-04　容量刚好是多少

在同一个 goroutine 中先发送 N 个数，再读回。改变缓冲容量，解释哪一次发送必须等待读者。

**验收**　用 N=3 分别试容量 2 和 3。用受控接收端解除阻塞，读回顺序与写入一致。

[打开本地 TDD 练习](../practice/l1-04/README.zh-CN.md)

[Golings · channels1](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/channels/channels1/main_test.go) · [并发专项 · BufferFullDemo](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/01_channel_semantics.go#L55)

<a id="l1-05"></a>

### L1-05　关闭之后还能读到什么

先向缓冲 channel 发送一个整数 0，再关闭。依次记录两次接收得到的值与 ok，并说明再次发送会怎样。

**验收**　能区分业务数据 0 和队列耗尽后的零值。用字符串或切片复做，写出不同元素类型的零值。

[打开本地 TDD 练习](../practice/l1-05/README.zh-CN.md)

[interview-go · Q018](https://github.com/lifei6671/interview-go/blob/ac017e269c91983889f4dbd392c6318435f4239f/question/q018.md) · [并发专项 · ClosedChannelReceive](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/01_channel_semantics.go#L70) · [Cutajar 7.2（字符串） · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter7/exercise7.2a/closing.go) · [Cutajar 7.2（切片） · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter7/exercise7.2b/closing.go)

<a id="l1-06"></a>

### L1-06　只读、只写与消息中继

拆成生成、中继和接收三个函数，用参数和返回值的 channel 方向表达各自的权限。

**验收**　发出的两个字符串都到达终点。将只读参数用作发送端时，编译器会报错。

[打开本地 TDD 练习](../practice/l1-06/README.zh-CN.md)

[Learnly · 02-channel/04-channel](https://github.com/andcloudio/go-concurrency-exercises/blob/96592113a1f4a4c498e1efb60ddb2325d6ce2b3b/01-exercise/02-channel/04-channel/main.go) · [Golings · channels2](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/channels/channels2/main_test.go)

<a id="l1-07"></a>

### L1-07　让生成器交付自己的输出

设计返回只读 channel 的函数。调用方随时可以开始 range，生产者负责结束消息流。

**验收**　分别传入 0 个和 3 个值，两次 range 都结束，消费者不需要事先知道长度。

[打开本地 TDD 练习](../practice/l1-07/README.zh-CN.md)

[Learnly · 02-channel/05-channel](https://github.com/andcloudio/go-concurrency-exercises/blob/96592113a1f4a4c498e1efb60ddb2325d6ce2b3b/01-exercise/02-channel/05-channel/main.go)

<a id="l1-08"></a>

### L1-08　乒乓传数

两个 goroutine 通过一个无缓冲 channel 传递整数，每次接球都递增，到 10 时结束。

**验收**　接球记录严格交替，终值只出现一次。两个 goroutine 都发出退出信号。

[打开本地 TDD 练习](../practice/l1-08/README.zh-CN.md)

[Ardan Labs · channels 1](https://github.com/ardanlabs/gotraining/blob/b906d60a4f9174d4953f258c849fa8e881a142e6/topics/go/concurrency/channels/exercises/template1/template1.go)

## 从一次同步到多路通信

<a id="l1-09"></a>

### L1-09　三个回调按序执行

分别从三个 goroutine 调用 first、second、third。设计协调方式，无论先启动谁都按指定顺序执行回调。

**验收**　枚举三者的六种启动排列，每次回调轨迹都是 first、second、third。

[打开本地 TDD 练习](../practice/l1-09/README.zh-CN.md)

[力扣 1114 · Go 移植](https://leetcode.cn/problems/print-in-order/) · [信号量谜题 · Signaling](https://allendowney.github.io/LittleBookOfSemaphores/sections/signaling.html)

<a id="l1-10"></a>

### L1-10　两边都完成第一步再继续

A、B 各有前后两步。允许两个前置步骤以任意顺序执行，任意后置步骤都必须等对方的前置步骤。

**验收**　分别先放行 A 和 B，用事件记录检查两条跨 goroutine 的先后关系。

[打开本地 TDD 练习](../practice/l1-10/README.zh-CN.md)

[信号量谜题 · Rendezvous](https://allendowney.github.io/LittleBookOfSemaphores/sections/rendezvous.html)

<a id="l1-11"></a>

### L1-11　交替输出 Foo 和 Bar

给两个 goroutine 分配不同的打印回调，各自执行 n 次。再做中文变体，将每轮改为两个数字与两个字母。

**验收**　n=3 恰好得到 foobarfoobarfoobar。中文题面给出的示例以 12AB34CD 开头，以 2526YZ2728 结束。

[打开本地 TDD 练习](../practice/l1-11/README.zh-CN.md)

[力扣 1115 · Go 移植](https://leetcode.cn/problems/print-foobar-alternately/) · [interview-go · Q001](https://github.com/lifei6671/interview-go/blob/ac017e269c91983889f4dbd392c6318435f4239f/question/q001.md)

<a id="l1-12"></a>

### L1-12　最先就绪的输入

用 select 等待两个 channel 中任意一个有值，返回收到的值。

**验收**　分别控制只有左边、只有右边就绪。两边都就绪时接受任一合法结果。

[打开本地 TDD 练习](../practice/l1-12/README.zh-CN.md)

[Golings · select1](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/select/select1/main_test.go) · [并发专项 · FirstResponse](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/03_select.go#L36) · [Hugo Cruz · 第 5 题](https://github.com/Hugo-cruz/golang-concurrency-exercises/blob/3f0ff5ee6de27a7f451af9975b655ca423cca4b2/README.md#L35)

<a id="l1-13"></a>

### L1-13　尝试一次收发

编写 TrySend 和 TryReceive。此刻无法完成就返回状态，并保留值类型的零值作为合法数据。

**验收**　对空、满、恰好放有 0 的缓冲区各测一次。每次调用都能立即返回。

[打开本地 TDD 练习](../practice/l1-13/README.zh-CN.md)

[Golings · select3](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/select/select3/main_test.go) · [并发专项 · TrySend](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/03_select.go#L101) · [并发专项 · TryReceive](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/03_select.go#L110)

<a id="l1-14"></a>

### L1-14　推演 nil channel 的 select

打开原题，先遮住答案。逐轮写下缓冲区里有什么、哪条分支就绪，以及变量被设为 nil 后发生什么。

**验收**　先写出打印序列，再运行对照。给出每一轮选择该分支的理由。

[打开本地 TDD 练习](../practice/l1-14/README.zh-CN.md)

[Go 101 · Channel 1](https://go101.org/quizzes/channel-1.html)

<a id="l1-15"></a>

### L1-15　两个生产者共用出口

两个生产者各送 10 个数到同一 channel，由另一个 goroutine 消费。规定谁有权关闭共享出口。

**验收**　记录里有 20 次消费。让任一生产者先结束，另一方仍能继续发送，函数只在消费结束后返回。

[打开本地 TDD 练习](../practice/l1-15/README.zh-CN.md)

[Learning Go 12 章第 1 题](https://github.com/learning-go-book-2e/ch12/blob/08720ea422a3c0f0076ed6efc11147687f47163d/exercise_solutions/ex1/main.go) · [Golings · safety3](https://github.com/madhank93/golings/blob/a8d22485b910b9c605d45030a4c0a3c75168dc4c/exercises/goroutine_safety/safety3/main_test.go)

<a id="l1-16"></a>

### L1-16　两个出口分别关闭

两个生产者各有自己的 channel。用一个 for-select 循环读取，并把来源与数字一起记录。

**验收**　先关闭左边，右边仍能继续。各收 10 个数，结束后没有额外的零值。

[打开本地 TDD 练习](../practice/l1-16/README.zh-CN.md)

[Learning Go 12 章第 2 题](https://github.com/learning-go-book-2e/ch12/blob/08720ea422a3c0f0076ed6efc11147687f47163d/exercise_solutions/ex2/main.go)

<a id="l1-17"></a>

### L1-17　等价二叉树

为二叉搜索树编写 Walk，将中序遍历结果逐个发送。再编写 Same，比对两棵树的值序列。

**验收**　不同形状、相同值序列得到 true。不同值、不同长度得到 false。提前判定不等后，两棵树的遍历 goroutine 都能退出。

[打开本地 TDD 练习](../practice/l1-17/README.zh-CN.md)

[Go Tour · Equivalent Binary Trees](https://go.dev/tour/concurrency/8)

<a id="l1-18"></a>

### L1-18　收齐并发生成的 100 个数

让 100 个 goroutine 各生成一个数，先让所有发送者完成，再由主程序收集，缓冲区容量取满足条件的最小值。

**验收**　暂停接收时全部 100 次发送仍能完成。最终有 100 个结果，允许随机值重复。

[打开本地 TDD 练习](../practice/l1-18/README.zh-CN.md)

[Ardan Labs · channels 2](https://github.com/ardanlabs/gotraining/blob/b906d60a4f9174d4953f258c849fa8e881a142e6/topics/go/concurrency/channels/exercises/template2/template2.go)

<a id="l1-19"></a>

### L1-19　过滤后还有多少条消息

最多启动 100 个生产者，每个生成一个整数，只有奇数才发送。接收端需要自己判断何时结束。

**验收**　用固定序列代替随机源，覆盖全偶、全奇和混合三组，结果的数量和内容均正确。

[打开本地 TDD 练习](../practice/l1-19/README.zh-CN.md)

[Ardan Labs · channels 3](https://github.com/ardanlabs/gotraining/blob/b906d60a4f9174d4953f258c849fa8e881a142e6/topics/go/concurrency/channels/exercises/template3/template3.go)

<a id="l1-20"></a>

### L1-20　停止消息与确认

发送一串消息，最后发 STOP。接收方处理完后回送确认，发起方收到确认才返回。

**验收**　在接收方处理最后一条消息时将其暂停，此时发起方仍在等待。放行后双方结束。

[打开本地 TDD 练习](../practice/l1-20/README.zh-CN.md)

[Cutajar 7.1 · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter7/exercise7.1/messagepassingstop.go)

# L7　工程项目与分布式实验

[总目录](../README.zh-CN.md) · [上一层](06-synchronization-puzzles.zh-CN.md) · [题源索引](../SOURCES.zh-CN.md) · [English](07-projects-and-labs.md)

**先修**　能组合流水线、超时与同步，能用假时钟、假后端或本地服务驱动测试。MIT 实验还需要 RPC 与分布式系统基础。

**通关标准**　能在真实接口边界处理并发、错误和退出。挑战多节点实验时，还要在重试、断连和重启中维持正确结果。

**先做这 5 题**　[慢订阅者的消息策略](#l7-04) → [受限并发的文件摘要树](#l7-08) → [同一个键只计算一次](#l7-15) → [限时排空任务处理器](#l7-18) → [把 MapReduce 任务分给进程](#l7-23)

## 组合 I/O、状态和退出路径

<a id="l7-01"></a>

### L7-01　半关闭的回声连接

GoPL 8.3 让客户端在标准输入结束后关闭 TCP 写端并继续读。8.4 再让服务器等待已派发的回声任务，最后关闭写端。

**验收**　客户端发送两行后立即半关闭，仍能读到两行对应的全部回声，最后正常读到 EOF。

[打开本地 TDD 练习](../practice/l7-01/README.zh-CN.md)

[GoPL 8.3 · 配套示例](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch8/netcat3) · [GoPL 8.4 · 配套示例](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch8/reverb2)

<a id="l7-02"></a>

### L7-02　并发文件服务

GoPL 8.2 要求实现支持切换目录、列出文件和传输文件的并发 FTP 服务。用本机临时目录练习每个会话独立的状态。

**验收**　两个客户端分别进入不同目录，同时上传或取回同名文件，读到各自目录的内容。关闭一个会话后另一个仍能工作。

[打开本地 TDD 练习](../practice/l7-02/README.zh-CN.md)

[GoPL 8.2 · 配套示例](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch8/clock2)

<a id="l7-03"></a>

### L7-03　聊天室的成员与昵称

给聊天服务器加入成员名册和登录昵称。处理用户进入、发言、离开与重复查询。

**验收**　让 A 先进入、B 后进入，B 收到当前在线用户的名册。发言带正确昵称，离开的 A 不再出现在后续名册中。

[打开本地 TDD 练习](../practice/l7-03/README.zh-CN.md)

[GoPL 8.12 · 配套示例](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch8/chat) · [GoPL 8.14 · 配套示例](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch8/chat)

<a id="l7-04"></a>

### L7-04　慢订阅者的消息策略

实现广播、订阅与取消订阅。慢客户端可以丢掉本次消息，快客户端继续收到广播。

**验收**　让一名读者停止接收，快读者仍收到后续消息。同时执行发布和退订，检查没有向已关闭 channel 发送。

[打开本地 TDD 练习](../practice/l7-04/README.zh-CN.md)

[Go Concurrency Patterns · Broker](https://github.com/foadHoseyni/go-concurrency-patterns/blob/21c25244f544f2d5746cafbf840138fc78740ea1/syncx/ex6_broker.go) · [GoPL 8.15 · 配套示例](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch8/chat)

<a id="l7-05"></a>

### L7-05　空闲连接的清理

先让回声服务在 10 秒未收到输入后断开，再为聊天服务实现各客户端独立的空闲计时。

**验收**　让 A 保持沉默、B 持续发言。A 到期离开，B 仍在线。A 在到期前发言则重置自己的计时。

[打开本地 TDD 练习](../practice/l7-05/README.zh-CN.md)

[GoPL 8.8 · 配套示例](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch8/reverb2) · [GoPL 8.13 · 配套示例](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch8/chat)

<a id="l7-06"></a>

### L7-06　可取消的同站爬虫与离线镜像

在去重遍历的基础上约束主机、重写站内链接并接入可取消的 HTTP 请求。用同机测试站点和假解析器构造图。

**验收**　测试环、重复边、跨主机链接和阻塞请求。生成的镜像可离线跳转，取消后在途请求收到通知。

[打开本地 TDD 练习](../practice/l7-06/README.zh-CN.md)

[GoPL 8.7 · 配套示例](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch8/crawl2) · [GoPL 8.10 · 配套示例](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch8/crawl2) · [力扣 1242 · Go 移植（会员题）](https://leetcode.cn/problems/web-crawler-multithreaded/)

<a id="l7-07"></a>

### L7-07　按根目录持续报告磁盘用量

GoPL 8.9 要求同时遍历多个起始目录，定期显示每个根目录各自的汇总值。

**验收**　用临时目录预埋不同大小的文件。阻塞一个子目录时其他根仍有进度。完成后的各项分别等于串行统计。

[打开本地 TDD 练习](../practice/l7-07/README.zh-CN.md)

[GoPL 8.9 · 配套示例](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch8/du3)

<a id="l7-08"></a>

### L7-08　受限并发的文件摘要树

将遍历、文件散列和收集拆成流水线，限制同时工作的散列器数量，允许出错时整条流水线收尾。

**验收**　空目录得到空表。比较每个路径与串行摘要，注入一个可重复的读取错误，检查错误返回和 worker 退出。

[打开本地 TDD 练习](../practice/l7-08/README.zh-CN.md)

[官方案例改编 · Pipelines · 有界并行](https://go.dev/blog/pipelines#bounded-parallelism)

<a id="l7-09"></a>

### L7-09　目录的单一稳定指纹

并行计算各文件摘要，再以确定的文件顺序合成目录的一个摘要值。

**验收**　让最后一个文件最先完成，结果仍与串行版相同。空目录也能返回一个定义清楚的结果。

[打开本地 TDD 练习](../practice/l7-09/README.zh-CN.md)

[Cutajar 10.1 · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter10/exercise10.1/dirhashconcurrent.go)

<a id="l7-10"></a>

### L7-10　给顺序图像处理加流水线

从课程提供的串行图像程序拆出读取、变换和写入阶段，允许多张图片同时处于不同阶段。

**验收**　准备两张像素已知的小图。产物逐像素吻合，模拟下游提前停止时上游能释放已打开的资源。

[打开本地 TDD 练习](../practice/l7-10/README.zh-CN.md)

[Learnly · 02-pipeline/04-image-processing-sequential](https://github.com/andcloudio/go-concurrency-exercises/blob/96592113a1f4a4c498e1efb60ddb2325d6ce2b3b/02-exercise/02-pipeline/04-image-processing-sequential/main.go)

<a id="l7-11"></a>

### L7-11　计算一组文档的总行数

将教材的串行读取改成并发版本，汇总多个响应中的换行数，保留失败路径。

**验收**　用本地 HTTP 测试服务返回空文档、多行文档及错误状态。成功输入与串行计数相等，响应体均被关闭。

[打开本地 TDD 练习](../practice/l7-11/README.zh-CN.md)

[Cutajar 10.3 · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter10/exercise10.3/totallines.go)

<a id="l7-12"></a>

### L7-12　获取有序新闻并缓存

并发获取新闻详情，过滤不适合展示的条目，补齐前 N 条并保留排名。为结果页增加到期刷新。

**验收**　让排名靠后的条目先返回，并在最前面混入多条无效项。结果仍为前 N 条有效新闻。缓存命中时不再请求上游。

[打开本地 TDD 练习](../practice/l7-12/README.zh-CN.md)

[Gophercises · Quiet HN](https://github.com/gophercises/quiet_hn/blob/a46a1fecf2b80e1b0064c398714e06ac82a847de/README.md#concurrency)

<a id="l7-13"></a>

### L7-13　并发会话的过期清理

请求处理程序更新最后活动时间，后台定期清除失活会话。使用原题中的活动与清理期限。

**验收**　持续更新的会话保留。原题中静默超过 5 秒的会话最迟约第 7 秒消失。让扫描与续期重叠并运行 -race。

[打开本地 TDD 练习](../practice/l7-13/README.zh-CN.md)

[loong · 5-session-cleaner](https://github.com/loong/go-concurrency-exercises/blob/39c1ab9b02c0cc21bd66ea1e31335c4bf4dd6708/5-session-cleaner/README.md)

<a id="l7-14"></a>

### L7-14　修复并发 LRU 缓存

保护缓存索引、淘汰顺序以及请求慢数据库的路径，让并发命中和淘汰都能正确更新状态。

**验收**　用小容量构造可预测的淘汰顺序，然后跑原题测试与 -race。另记录在模拟慢数据库下的运行时间。

[打开本地 TDD 练习](../practice/l7-14/README.zh-CN.md)

[loong · 2-race-in-cache](https://github.com/loong/go-concurrency-exercises/blob/39c1ab9b02c0cc21bd66ea1e31335c4bf4dd6708/2-race-in-cache/README.md)

<a id="l7-15"></a>

### L7-15　同一个键只计算一次

让同时查询同一键的调用共享这一次计算的值或错误。再做 GoPL 9.3 的可取消记忆化变体，决定哪些结果可以留在缓存里。

**验收**　同键重叠时底层调用一次，异键可同时开始。基础版完成后再请求会重新计算。缓存版中已取消的计算不留结果。

[打开本地 TDD 练习](../practice/l7-15/README.zh-CN.md)

[Go Concurrency Patterns · Group](https://github.com/foadHoseyni/go-concurrency-patterns/blob/21c25244f544f2d5746cafbf840138fc78740ea1/syncx/ex4_singleflight.go) · [并发专项 · NewSingleFlight](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/18_singleflight.go#L53) · [GoPL 9.3 · 配套示例](https://github.com/adonovan/gopl.io/tree/1ae3ec64947b7a5331b186f1b1138fc98c0f1c06/ch9/memo5)

<a id="l7-16"></a>

### L7-16　合并短时间内不同键的请求

实现请求合并器，将短窗口内的多个键一起交给批量后端，并把各键对应的结果还给原调用者。

**验收**　用屏障同时提交 A、B、A，检查后端批次、同键回复与异键路由。只有一个调用者时也会在窗口到期后收到回复。

[打开本地 TDD 练习](../practice/l7-16/README.zh-CN.md)

[并发专项 · NewRequestCoalescer](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/18_singleflight.go#L207)

<a id="l7-17"></a>

### L7-17　过载的 HTTP 工作队列

限制接入队列容量，用固定数量的 worker 处理连接，队列满时返回服务忙。

**验收**　占满 worker 和排队名额后再接入一个请求，收到 503。释放前面的任务后，新请求又能得到正常服务。

[打开本地 TDD 练习](../practice/l7-17/README.zh-CN.md)

[Cutajar 10.2 · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter10/exercise10.2/httpservernonblocking.go)

<a id="l7-18"></a>

### L7-18　限时排空任务处理器

让 Submit 与 Shutdown 可以并发。停机后停止接单，排空已接任务，超出期限时取消仍在执行的处理函数。

**验收**　将一个任务卡在执行中，测试正常排空、截止取消和停机期间的新提交。每个被接纳的任务都有明确去向。

[打开本地 TDD 练习](../practice/l7-18/README.zh-CN.md)

[Go Concurrency Patterns · Processor](https://github.com/foadHoseyni/go-concurrency-patterns/blob/21c25244f544f2d5746cafbf840138fc78740ea1/syncx/ex7_shutdown.go)

<a id="l7-19"></a>

### L7-19　处理第一次和第二次中断

在有后台进程的程序里处理 SIGINT，第一次通知它自行停止，第二次在它仍未退出时立即结束。

**验收**　在子进程或可注入的信号输入上测试。一次中断让清理完成，两次中断能打断被刻意卡住的清理。

[打开本地 TDD 练习](../practice/l7-19/README.zh-CN.md)

[loong · 4-graceful-sigint](https://github.com/loong/go-concurrency-exercises/blob/39c1ab9b02c0cc21bd66ea1e31335c4bf4dd6708/4-graceful-sigint/README.md)

<a id="l7-20"></a>

### L7-20　多个机器人共享一个房间

完成 Exercism Go 的第 2、3 步。让房间与机器人分别运行，通过 channel 报告移动、碰撞、日志和最终位置。

**验收**　一台机器人不能穿墙。多台机器人不能占用同一格。收完脚本后汇报最终位置，并覆盖重复名字与非法动作。

[打开本地 TDD 练习](../practice/l7-20/README.zh-CN.md)

[Exercism Go · robot-simulator](https://github.com/exercism/go/tree/2f585bfb2d747b57b1031585de881d36902fd635/exercises/practice/robot-simulator)

<a id="l7-21"></a>

### L7-21　双向目录遍历器

一个 goroutine 展开目录并输出路径，另一个读取文件信息并把新发现的目录送回。设计双方都在发送时仍能前进的协议。

**验收**　构造两侧同时产生待发送项的目录树。每个文件输出一次，所有目录处理完后两端退出。

[打开本地 TDD 练习](../practice/l7-21/README.zh-CN.md)

[Cutajar 11.2 · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter11/exercise11.2/allfilesinfoselect.go)

<a id="l7-22"></a>

### L7-22　并发连接池的借还

按上限管理可复用连接，支持等待借用、归还和关闭。用可注入的工厂模拟连接，避免依赖外部数据库。

**验收**　占满池后再借会等待或按 context 退出。归还后等待者可继续，关闭后新请求得到错误，活跃连接不超过上限。

[打开本地 TDD 练习](../practice/l7-22/README.zh-CN.md)

[并发专项 · NewDBPool](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/20_real_world.go#L117) · [并发专项 · NewConnectionPool](https://github.com/danyjacob45/go-concurrency-exercises/blob/d9f8acff637dce26140e9925df9845282ff78439/12_semaphore.go#L191)

## 用实验测试套件验证多节点并发

<a id="l7-23"></a>

### L7-23　把 MapReduce 任务分给进程

完成 MIT 6.5840 Lab 1。协调者并发处理 worker 的任务申请、完成报告和任务重派。

**验收**　运行课程提供的单词统计与索引测试，再在工作中途终止一个 worker，检查能重新分配且最终输出正确。

[打开本地 TDD 练习](../practice/l7-23/README.zh-CN.md)

[MIT 6.5840 · Lab 1](https://pdos.csail.mit.edu/6.824/labs/lab-mr.html)

<a id="l7-24"></a>

### L7-24　版本化键值存储与分布式锁

完成 Lab 2。用版本号判定并发 Put 能否成功，再通过 Clerk 的 Get、Put 实现多客户端互斥锁。

**验收**　覆盖两个客户端竞争同一版本、消息丢失与重试。按课程约定区分版本冲突和结果不确定，跑过锁与 KV 测试。

[打开本地 TDD 练习](../practice/l7-24/README.zh-CN.md)

[MIT 6.5840 · Lab 2](https://pdos.csail.mit.edu/6.824/labs/lab-kvsrv1.html)

<a id="l7-25"></a>

### L7-25　Raft 的选举与复制

完成 Lab 3A、3B。在不同节点并行处理心跳、投票和日志复制，同时让应用方按序收到已提交条目。

**验收**　同一任期最多一位领导者。断开并恢复节点后能继续提交。运行课程的 3A、3B 测试。

[打开本地 TDD 练习](../practice/l7-25/README.zh-CN.md)

[MIT 6.5840 · Lab 3](https://pdos.csail.mit.edu/6.824/labs/lab-raft1.html)

<a id="l7-26"></a>

### L7-26　Raft 的重启与快照

继续 Lab 3C、3D。让节点重启时恢复必要状态，用快照压缩历史，并支持落后节点追赶。

**验收**　在重复重启、日志压缩及落后节点重新加入时运行 3C、3D 测试，确认已提交的状态保持一致。

[打开本地 TDD 练习](../practice/l7-26/README.zh-CN.md)

[MIT 6.5840 · Lab 3](https://pdos.csail.mit.edu/6.824/labs/lab-raft1.html)

<a id="l7-27"></a>

### L7-27　容错键值服务

完成 Lab 4A–4C，把客户端请求、Raft 提交、状态机应用及调用者回复对应起来，再引入快照。

**验收**　多客户端并发且领导者切换时，通过课程的线性一致性测试。启用快照后再验证重启恢复。

[打开本地 TDD 练习](../practice/l7-27/README.zh-CN.md)

[MIT 6.5840 · Lab 4](https://pdos.csail.mit.edu/6.824/labs/lab-kvraft1.html)

<a id="l7-28"></a>

### L7-28　并发迁移分片

完成 Lab 5A–5C，在服务请求的同时迁移分片。使控制器中断后可以恢复，并允许多个控制器竞争变更配置。

**验收**　在迁移时持续读写，覆盖旧配置请求、控制器故障和两个控制器同时操作。运行课程各部分的测试。

[打开本地 TDD 练习](../practice/l7-28/README.zh-CN.md)

[MIT 6.5840 · Lab 5](https://pdos.csail.mit.edu/6.824/labs/lab-shard1.html)

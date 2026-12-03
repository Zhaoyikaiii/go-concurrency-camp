# L6　经典同步问题与原语实现

[总目录](../README.zh-CN.md) · [上一层](05-debugging-and-measurement.zh-CN.md) · [下一层](07-projects-and-labs.zh-CN.md) · [题源索引](../SOURCES.zh-CN.md) · [English](06-synchronization-puzzles.md)

**先修**　熟悉 Mutex、Cond、channel 与原子操作，能区分互斥、死锁和饥饿。

**通关标准**　能用事件轨迹验证容量、次序和互斥，并在说明调度假设后论证等待者如何取得进展。

**先做这 5 题**　[可重复使用的屏障](#l6-01) → [哲学家就餐](#l6-10) → [拼出一分子水](#l6-11) → [四人过河](#l6-17) → [公交到站时封闭本轮队列](#l6-25)

## 从一轮同步到多轮协议

<a id="l6-01"></a>

### L6-01　可重复使用的屏障

让固定的 N 个参与者重复执行多轮任务，每轮开始下一阶段前都要等本轮所有人。

**验收**　记录 50 轮到达与放行事件。提前到达下一轮的参与者不能拿上一轮的信号让本轮提前完成。

[打开本地 TDD 练习](../practice/l6-01/README.zh-CN.md)

[信号量谜题 · Reusable barrier](https://allendowney.github.io/LittleBookOfSemaphores/sections/reusable-barrier.html)

<a id="l6-02"></a>

### L6-02　可尝试获取的读写锁

从自制读写锁出发，给写者和读者分别实现立即返回的 TryWriteLock、TryReadLock。

**验收**　读锁在手时可再加读锁，尝试写锁应失败。写锁在手时两类尝试都失败，释放后可成功。

[打开本地 TDD 练习](../practice/l6-02/README.zh-CN.md)

[Cutajar 4.2 · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter4/exercise4.2/readtrywritemutex.go) · [Cutajar 4.3 · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter4/exercise4.3/tryreadwritemutex.go)

<a id="l6-03"></a>

### L6-03　只用 channel 实现一次执行

为多个调用者实现 Do(f)，协调原语只用 channel。考虑 f 正在执行时新调用者看见的状态。

**验收**　让首个 f 等待测试信号，并发调用均须等其完成。高并发下计数为 1。

[打开本地 TDD 练习](../practice/l6-03/README.zh-CN.md)

[Go Concurrency Quizzes · channel once](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Channel-Based%20Implementation%20of%20%3Conce%3E/README.md)

<a id="l6-04"></a>

### L6-04　只用 channel 等待任务组

按给定接口实现登记数量、Done 和 Wait 的单轮 Group，明确等待者与最后一个完成者之间的同步。

**验收**　先登记三项，完成两项时 Wait 仍等待，补上最后一项才返回。空任务组也能完成。

[打开本地 TDD 练习](../practice/l6-04/README.zh-CN.md)

[Go Concurrency Quizzes · group](https://github.com/i474232898/go-concurrency-quizzes/blob/284a9c3d136cea4cefc26c87dec1a8baefbc85a0/Custom%20WaitGroup%20with%20Channel%20Synchronization/README.md)

<a id="l6-05"></a>

### L6-05　给 channel 建一个条件变量模型

用锁、条件变量和队列实现 Send、Receive，在正容量下支持缓冲，容量为零时进行收发交接。

**验收**　容量 2 时第三次写等待空位。容量 0 时先到的发送方要等到配对的接收方，依次核对消息顺序。

[打开本地 TDD 练习](../practice/l6-05/README.zh-CN.md)

[Cutajar 7.4 · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter7/exercise7.4/channelcondvar.go)

<a id="l6-06"></a>

### L6-06　由读者与写者共享资料室

设计多个读者可同时读、写者独占的协议，然后尝试在连续读流下保证已排队的写者取得机会。

**验收**　用事件记录检查所有互斥约束。给出持续有读者到来时，写者最终可以进入的理由及调度假设。

[打开本地 TDD 练习](../practice/l6-06/README.zh-CN.md)

[信号量谜题 · Readers-writers problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/readers-writers-problem.html)

<a id="l6-07"></a>

### L6-07　不会无限插队的互斥门

用书中的信号量假设设计有界等待的互斥机制，将“同一时刻最多一人”与“等待者终会轮到”分别论证。

**验收**　在有限参与者和明确调度假设下说明等待界限。安排一个频繁重新申请的 goroutine，检查其他等待者的进度。

[打开本地 TDD 练习](../practice/l6-07/README.zh-CN.md)

[信号量谜题 · No-starve mutex](https://allendowney.github.io/LittleBookOfSemaphores/sections/no-starve-mutex.html)

<a id="l6-08"></a>

### L6-08　用原子指令做自旋锁与 TryLock

用原子布尔状态实现 Lock、Unlock，再添加只尝试一次的 TryLock。

**验收**　竞争状态下同时进入临界区的数量最多为 1。持锁期间 TryLock 及时失败，释放后能成功。

[打开本地 TDD 练习](../practice/l6-08/README.zh-CN.md)

[Cutajar 12.1 · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter12/exercise12.1/spinlockbool.go) · [Cutajar 12.2 · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter12/exercise12.2/spinlockbooltry.go)

<a id="l6-09"></a>

### L6-09　从自旋锁推广到计数信号量

用原子计数协调多个许可的竞争，尝试获取时要防止可用数变成负数。

**验收**　容量设为 2，让第三个调用者等待，前两个释放后它能取得许可。用事件验证峰值和最终可用数。

[打开本地 TDD 练习](../practice/l6-09/README.zh-CN.md)

[Cutajar 12.3 · 配套代码](https://github.com/cutajarj/ConcurrentProgrammingWithGo/blob/2a17dc3cf0547bb320f30c8bbdac9736cba0bf3c/exercises/chapter12/exercise12.3/spinsemaphore.go)

## 多种角色共享资源

<a id="l6-10"></a>

### L6-10　哲学家就餐

五个 goroutine 各需要左右两把叉子才能吃饭，协调拿取、进餐和归还。

**验收**　记录每把叉子的占用者。同一把叉子始终只归一人，五人都能完成指定轮数，并说明如何避免循环等待。

[打开本地 TDD 练习](../practice/l6-10/README.zh-CN.md)

[力扣 1226 · Go 移植](https://leetcode.cn/problems/the-dining-philosophers/) · [UCI · 模块 4](https://www.coursera.org/learn/golang-concurrency) · [信号量谜题 · Dining philosophers](https://allendowney.github.io/LittleBookOfSemaphores/sections/dining-philosophers.html) · [鸟窝研讨课 · Go 例程](https://github.com/smallnest/dive-to-gosync-workshop/blob/1980cede07ea857df8a1845a08291f16deafbf53/11.classical_problems/dining_philosophers_problem1/main.go)

<a id="l6-11"></a>

### L6-11　拼出一分子水

两类 goroutine 分别调用氢、氧回调。每组三个回调必须恰好配成一个水分子。

**验收**　打乱足量 H 和 O 的到达次序，每连续三个输出都有两个 H、一个 O。组内次序允许变化。

[打开本地 TDD 练习](../practice/l6-11/README.zh-CN.md)

[力扣 1117 · Go 移植](https://leetcode.cn/problems/building-h2o/) · [信号量谜题 · Building H₂O](https://allendowney.github.io/LittleBookOfSemaphores/sections/building-ho.html) · [鸟窝研讨课 · Go 例程](https://github.com/smallnest/dive-to-gosync-workshop/blob/1980cede07ea857df8a1845a08291f16deafbf53/7.orchestration/water/water_test.go)

<a id="l6-12"></a>

### L6-12　三种原料的配对

供应者每轮放出两种不同的原料，缺少这两种的角色才可消费。进阶版允许供应者继续投放并积累库存。

**验收**　逐轮版本每次只唤醒正确角色。积累版核对每种原料的投放、剩余与消耗数量。

[打开本地 TDD 练习](../practice/l6-12/README.zh-CN.md)

[信号量谜题 · Cigarette smokers problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/cigarette-smokers-problem.html) · [信号量谜题 · Generalized Smokers Problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/generalized-smokers-problem.html)

<a id="l6-13"></a>

### L6-13　空锅只叫一次厨师

多名用餐者轮流从锅里取一份，锅空时请求厨师一次补足 M 份。

**验收**　让多名用餐者同时遇到空锅。一次补锅只触发一次请求，食用和剩余量与总供给相符。

[打开本地 TDD 练习](../practice/l6-13/README.zh-CN.md)

[信号量谜题 · The dining savages problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/the-dining-savages-problem.html)

<a id="l6-14"></a>

### L6-14　会睡觉的理发师

为一位理发师、有限等候位及陆续到达的顾客建模，满员时允许离开。再要求按入队先后服务。

**验收**　空店时理发师等待，首位顾客能唤醒他。检查入店、放弃和完成的记录，FIFO 版还要核对服务顺序。

[打开本地 TDD 练习](../practice/l6-14/README.zh-CN.md)

[信号量谜题 · The barbershop problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/the-barbershop-problem.html) · [信号量谜题 · The FIFO barbershop](https://allendowney.github.io/LittleBookOfSemaphores/sections/the-fifo-barbershop.html)

<a id="l6-15"></a>

### L6-15　多理发师、沙发与收银

处理 Hilzer 理发店的三把理发椅、四个沙发位和单个收银环节。顾客经历站立、候座、理发和付款。

**验收**　店内人数不超过 20，各位置容量符合题意。按沙发和站立区的排队规则服务，同一时间最多处理一笔付款。

[打开本地 TDD 练习](../practice/l6-15/README.zh-CN.md)

[信号量谜题 · Hilzer's Barbershop problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/hilzers-barbershop-problem.html)

<a id="l6-16"></a>

### L6-16　驯鹿和精灵同时找圣诞老人

九头驯鹿就绪或三名精灵成组时唤醒协调者，两种条件同时满足时按原题优先级处理。

**验收**　先让两种请求都准备好，验证驯鹿先得到服务。当前三名精灵的问题未解决时，下一组留在等待区。

[打开本地 TDD 练习](../practice/l6-16/README.zh-CN.md)

[信号量谜题 · The Santa Claus problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/the-santa-claus-problem.html)

<a id="l6-17"></a>

### L6-17　四人过河

两类乘客合乘四人船，允许同类四人或各两人。选出一位船长，所有同船乘客登船后才能开船。

**验收**　记录每一船的组成和开船事件。没有 3+1 配比，每船恰有一次开船，前后两船的登船事件不交叉。

[打开本地 TDD 练习](../practice/l6-17/README.zh-CN.md)

[信号量谜题 · River crossing problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/river-crossing-problem.html)

<a id="l6-18"></a>

### L6-18　单车到多车过山车

先让一辆容量 C 的车满员发车、全员下车后再装客。再允许多车同时在轨道行驶。

**验收**　单车每轮载客数恰为 C。多车能同时行驶，每次仅一车上客，且按上客车次顺序完成下客。

[打开本地 TDD 练习](../practice/l6-18/README.zh-CN.md)

[信号量谜题 · The roller coaster problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/the-roller-coaster-problem.html) · [信号量谜题 · Multi-car Roller Coaster problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/multi-car-roller-coaster-problem.html)

<a id="l6-19"></a>

### L6-19　搜索、插入与删除并存

在链表上允许多名搜索者、一名插入者与搜索者共存。删除者必须独占。

**验收**　构造各角色两两相遇的测试，检查允许的重叠确实发生，并验证删除时没有其他角色活动。用 -race 检查链表访问。

[打开本地 TDD 练习](../practice/l6-19/README.zh-CN.md)

[信号量谜题 · The search-insert-delete problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/the-search-insert-delete-problem.html)

<a id="l6-20"></a>

### L6-20　分组共用容量有限的通道

同一时段只允许同类进入卫生间，容量为三。再为另一类持续排队的情况加入防饥饿策略。另做容量为五的双向绳桥变体。

**验收**　用事件检查容量和同类约束。持续喂入当前方向的请求时，说明什么时候停止放行、何时切换。

[打开本地 TDD 练习](../practice/l6-20/README.zh-CN.md)

[信号量谜题 · The unisex bathroom problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/the-unisex-bathroom-problem.html) · [信号量谜题 · No-starve unisex bathroom problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/no-starve-unisex-bathroom-problem.html) · [信号量谜题 · Baboon crossing problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/baboon-crossing-problem.html)

<a id="l6-21"></a>

### L6-21　按多数切换通行组

两组共享一条路径，同组可以共用。等待一方占多数时，关闭当前组的入口，排空后交接。

**验收**　构造等候人数反超的场景，记录停止入场、最后一人离开和另一组获准的顺序。

[打开本地 TDD 练习](../practice/l6-21/README.zh-CN.md)

[信号量谜题 · The Modus Hall Problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/the-modus-hall-problem.html)

<a id="l6-22"></a>

### L6-22　寿司吧满座后整桌离场

五个座位未满时可以补人，一旦坐满五人，直到这桌所有人离开才接待下一批。

**验收**　满座后只离开四人时，新到顾客仍等待。第五人离开后按空位接人，同时在座最多五人。

[打开本地 TDD 练习](../practice/l6-22/README.zh-CN.md)

[信号量谜题 · The sushi bar problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/the-sushi-bar-problem.html)

<a id="l6-23"></a>

### L6-23　托育中心的动态配额

成人和儿童各自可以进入或离开，始终保持儿童人数不超过成人数的三倍。

**验收**　两名成人同时想离开时，验证剩余容量。一位成人进入后，原来被挡住的儿童能继续。

[打开本地 TDD 练习](../practice/l6-23/README.zh-CN.md)

[信号量谜题 · The child care problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/the-child-care-problem.html)

<a id="l6-24"></a>

### L6-24　巡查中的房间

协调学生与管理员。管理员可在空房或超过 50 名学生时进入，在房内时阻止新学生，并在学生离开后再离开。

**验收**　覆盖 0、50、51 三个边界。在清场过程中允许原学生离开，管理员仍在房内时无新学生进入。

[打开本地 TDD 练习](../practice/l6-24/README.zh-CN.md)

[信号量谜题 · The room party problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/the-room-party-problem.html)

<a id="l6-25"></a>

### L6-25　公交到站时封闭本轮队列

一班车最多载 50 人。到站时已经等候的人可上车，开始登车后到达的人留给下一班。

**验收**　空站立即发车。构造 51 名先到和 1 名晚到的情形，首班最多载 50 人，晚到者不会混入。

[打开本地 TDD 练习](../practice/l6-25/README.zh-CN.md)

[信号量谜题 · The Senate Bus problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/the-senate-bus-problem.html)

<a id="l6-26"></a>

### L6-26　按阶段颁证

给申请者、旁听者和法官建模。法官在场时限制入场，已入场者登记完毕才能确认，确认后才可领证。

**验收**　记录入场、登记、确认、领证、离场。申请者与旁听者在法官在场时的离场权限分别符合题意。

[打开本地 TDD 练习](../practice/l6-26/README.zh-CN.md)

[信号量谜题 · The Faneuil Hall problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/the-faneuil-hall-problem.html)

<a id="l6-27"></a>

### L6-27　餐厅里的最后一位用餐者

离席者须避免让一名仍在用餐的人独坐。进阶版在取餐后也要和别人协调入座。

**验收**　分别构造两人用餐先后吃完，以及一人先取完餐的情形。检查用餐中途与入座时的独坐约束。

[打开本地 TDD 练习](../practice/l6-27/README.zh-CN.md)

[信号量谜题 · Dining Hall problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/dining-hall-problem.html) · [信号量谜题 · Extended Dining Hall problem](https://allendowney.github.io/LittleBookOfSemaphores/sections/extended-dining-hall-problem.html)

<a id="l6-28"></a>

### L6-28　红绿灯路口

两条路共用一个路口，初始为第一条路绿灯。用回调控制切灯与通行，仅在必要时切换。

**验收**　排列来自同路与异路的车辆，确认同路连续通行时没有冗余切灯，不同道路不会同时穿过路口。

[打开本地 TDD 练习](../practice/l6-28/README.zh-CN.md)

[力扣 1279 · Go 移植（会员题）](https://leetcode.cn/problems/traffic-light-controlled-intersection/)

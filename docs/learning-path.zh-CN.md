# 学习路线与选题

[English](learning-path.md) · 简体中文

## 分层路线

| 层级 | 题数 | 先掌握 | 这一层解决的问题 |
| --- | ---: | --- | --- |
| [L1　goroutine 与 channel 入门](../exercises/01-goroutines-and-channels.zh-CN.md) | 20 | Go 函数、循环、切片 | 用 channel 传值、确认完成，判断缓冲、关闭和 nil 的行为。 |
| [L2　共享状态与同步](../exercises/02-shared-state.zh-CN.md) | 21 | L1 的收发与等待 | 保护共享状态，让转账、初始化、排队和唤醒在并发下也成立。 |
| [L3　流水线、扇入扇出与工作池](../exercises/03-pipelines-and-workers.zh-CN.md) | 28 | L1–L2 | 拆分与汇合任务，控制 worker 数量，在结果乱序到达时保持约定的顺序。 |
| [L4　取消、超时、限流与背压](../exercises/04-cancellation-and-limits.zh-CN.md) | 29 | 能独立写出 L3 的工作池 | 处理提前退出、错误传播、速率、在途数量和背压。 |
| [L5　竞态、死锁、泄漏与性能测量](../exercises/05-debugging-and-measurement.zh-CN.md) | 27 | L1–L4 的实现经验 | 从等待关系、竞态报告、虚拟时间、基准与执行跟踪解释程序行为。 |
| [L6　经典同步问题与原语实现](../exercises/06-synchronization-puzzles.zh-CN.md) | 28 | L2 的同步原语、L5 的交错分析 | 用 Go 实现多角色协议，推理互斥、进展和有界等待。 |
| [L7　工程项目与分布式实验](../exercises/07-projects-and-labs.zh-CN.md) | 28 | L3–L5，分布式部分另需 RPC 基础 | 为服务、缓存、爬虫和多节点系统处理取消、过载、重试与状态一致性。 |

## 第一次练习的 14 道题

每层选两题。左边练一个机制，右边把它放到更容易出错的场景里。可以按行往下练，遇到困难时从对应层级补题。

| 练习目标 | 第一道 | 第二道 |
| --- | --- | --- |
| 传值与收尾 | [用 channel 取回计算结果](../exercises/01-goroutines-and-channels.zh-CN.md#l1-02) | [两个生产者共用出口](../exercises/01-goroutines-and-channels.zh-CN.md#l1-15) |
| 从保护一个值到保护事务 | [并发计数器](../exercises/02-shared-state.zh-CN.md#l2-01) | [双账户转账](../exercises/02-shared-state.zh-CN.md#l2-09) |
| 从流水线到有界并发 | [整数流水线](../exercises/03-pipelines-and-workers.zh-CN.md#l3-07) | [固定数量的 worker](../exercises/03-pipelines-and-workers.zh-CN.md#l3-11) |
| 在等待时退出 | [取消一个被阻塞的生成器](../exercises/04-cancellation-and-limits.zh-CN.md#l4-03) | [限制同时在途的任务](../exercises/04-cancellation-and-limits.zh-CN.md#l4-18) |
| 解释与验证阻塞 | [等待组与满队列互等](../exercises/05-debugging-and-measurement.zh-CN.md#l5-07) | [验证“仍在等待”](../exercises/05-debugging-and-measurement.zh-CN.md#l5-17) |
| 跨轮次和跨角色同步 | [可重复使用的屏障](../exercises/06-synchronization-puzzles.zh-CN.md#l6-01) | [拼出一分子水](../exercises/06-synchronization-puzzles.zh-CN.md#l6-11) |
| 端到端的错误与退出 | [受限并发的文件摘要树](../exercises/07-projects-and-labs.zh-CN.md#l7-08) | [限时排空任务处理器](../exercises/07-projects-and-labs.zh-CN.md#l7-18) |

## 按主题查找

| 想练什么 | 对应题号 |
| --- | --- |
| channel 关闭与生命周期 | [L1-05](../exercises/01-goroutines-and-channels.zh-CN.md#l1-05) · [L1-15](../exercises/01-goroutines-and-channels.zh-CN.md#l1-15) · [L3-09](../exercises/03-pipelines-and-workers.zh-CN.md#l3-09) · [L4-07](../exercises/04-cancellation-and-limits.zh-CN.md#l4-07) |
| 顺序、背压与丢弃 | [L3-02](../exercises/03-pipelines-and-workers.zh-CN.md#l3-02) · [L3-20](../exercises/03-pipelines-and-workers.zh-CN.md#l3-20) · [L3-23](../exercises/03-pipelines-and-workers.zh-CN.md#l3-23) · [L4-24](../exercises/04-cancellation-and-limits.zh-CN.md#l4-24) · [L7-04](../exercises/07-projects-and-labs.zh-CN.md#l7-04) |
| Mutex、Cond、Once、atomic | [L2-01](../exercises/02-shared-state.zh-CN.md#l2-01) · [L2-10](../exercises/02-shared-state.zh-CN.md#l2-10) · [L2-14](../exercises/02-shared-state.zh-CN.md#l2-14) · [L5-12](../exercises/05-debugging-and-measurement.zh-CN.md#l5-12) · [L5-14](../exercises/05-debugging-and-measurement.zh-CN.md#l5-14) |
| context、errgroup 与提前返回 | [L4-08](../exercises/04-cancellation-and-limits.zh-CN.md#l4-08) · [L4-09](../exercises/04-cancellation-and-limits.zh-CN.md#l4-09) · [L4-12](../exercises/04-cancellation-and-limits.zh-CN.md#l4-12) · [L4-14](../exercises/04-cancellation-and-limits.zh-CN.md#l4-14) · [L4-29](../exercises/04-cancellation-and-limits.zh-CN.md#l4-29) |
| 信号量、限速与合批 | [L4-18](../exercises/04-cancellation-and-limits.zh-CN.md#l4-18) · [L4-19](../exercises/04-cancellation-and-limits.zh-CN.md#l4-19) · [L4-20](../exercises/04-cancellation-and-limits.zh-CN.md#l4-20) · [L4-21](../exercises/04-cancellation-and-limits.zh-CN.md#l4-21) · [L4-25](../exercises/04-cancellation-and-limits.zh-CN.md#l4-25) |
| singleflight、缓存和请求合并 | [L7-12](../exercises/07-projects-and-labs.zh-CN.md#l7-12) · [L7-14](../exercises/07-projects-and-labs.zh-CN.md#l7-14) · [L7-15](../exercises/07-projects-and-labs.zh-CN.md#l7-15) · [L7-16](../exercises/07-projects-and-labs.zh-CN.md#l7-16) |
| 数据竞争、死锁与 goroutine 泄漏 | [L5-04](../exercises/05-debugging-and-measurement.zh-CN.md#l5-04) · [L5-07](../exercises/05-debugging-and-measurement.zh-CN.md#l5-07) · [L5-08](../exercises/05-debugging-and-measurement.zh-CN.md#l5-08) · [L5-11](../exercises/05-debugging-and-measurement.zh-CN.md#l5-11) · [L5-15](../exercises/05-debugging-and-measurement.zh-CN.md#l5-15) |
| 虚拟时间、性能测量与跟踪 | [L5-16](../exercises/05-debugging-and-measurement.zh-CN.md#l5-16) · [L5-17](../exercises/05-debugging-and-measurement.zh-CN.md#l5-17) · [L5-19](../exercises/05-debugging-and-measurement.zh-CN.md#l5-19) · [L5-25](../exercises/05-debugging-and-measurement.zh-CN.md#l5-25) · [L5-26](../exercises/05-debugging-and-measurement.zh-CN.md#l5-26) |
| 经典同步与面试题 | [L1-09](../exercises/01-goroutines-and-channels.zh-CN.md#l1-09) · [L2-21](../exercises/02-shared-state.zh-CN.md#l2-21) · [L3-16](../exercises/03-pipelines-and-workers.zh-CN.md#l3-16) · [L6-10](../exercises/06-synchronization-puzzles.zh-CN.md#l6-10) · [L6-11](../exercises/06-synchronization-puzzles.zh-CN.md#l6-11) · [L6-25](../exercises/06-synchronization-puzzles.zh-CN.md#l6-25) |
| MapReduce、Raft 与分片 | [L7-23](../exercises/07-projects-and-labs.zh-CN.md#l7-23) · [L7-24](../exercises/07-projects-and-labs.zh-CN.md#l7-24) · [L7-25](../exercises/07-projects-and-labs.zh-CN.md#l7-25) · [L7-26](../exercises/07-projects-and-labs.zh-CN.md#l7-26) · [L7-27](../exercises/07-projects-and-labs.zh-CN.md#l7-27) · [L7-28](../exercises/07-projects-and-labs.zh-CN.md#l7-28) |

L7 末尾的 MIT 系列将任务租约、投票、快照、请求去重等目标提取为本地里程碑。完整的多节点项目要求见各题列出的课程来源。

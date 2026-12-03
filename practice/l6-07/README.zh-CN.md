# L6-07　不会无限插队的互斥门

用书中的信号量假设设计有界等待的互斥机制，将“同一时刻最多一人”与“等待者终会轮到”分别论证。

## 本地任务

本地实现 FIFO 的 TicketGate。Take 先领取单调票号；Enter(ticket,f) 依票号顺序独占执行并交给下一票。由此讨论有限等待假设。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/06-synchronization-puzzles.zh-CN.md#l6-07)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 入场顺序应由票号决定还是由抢锁速度决定？
2. 让最后一张票先尝试进门。
3. 当前票完成后再推进服务号。

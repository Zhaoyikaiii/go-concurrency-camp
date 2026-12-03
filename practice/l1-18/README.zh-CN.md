# L1-18　收齐并发生成的 100 个数

让 100 个 goroutine 各生成一个数，先让所有发送者完成，再由主程序收集，缓冲区容量取满足条件的最小值。

## 本地任务

FanOut 接受 n 个计算的索引函数，每个索引独立调用一次。返回容量刚好为 n 的 channel，任务全完成后关闭。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/01-goroutines-and-channels.zh-CN.md#l1-18)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 如果主程序最后才开始接收，会积累多少条消息？
2. 发送者各得到不同编号，暂停读端再观察完成数。
3. 计算缓冲需求时，按消息数量而非不同值的数量计。

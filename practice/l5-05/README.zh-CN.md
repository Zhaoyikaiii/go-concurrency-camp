# L5-05　复制已经加锁的结构体

阅读包含计数器和嵌入 Mutex 的结构体，预测按值复制后再 Lock 的结果。

## 本地任务

CounterHandle 可以按值复制。由 NewHandle 创建的所有副本应共享同一份计数和同步状态。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/05-debugging-and-measurement.zh-CN.md#l5-05)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 复制句柄时究竟复制了锁还是共享状态的引用？
2. 先加一次再复制，然后从两个副本分别更新。
3. 让数据和保护它的锁具有相同的共享范围。

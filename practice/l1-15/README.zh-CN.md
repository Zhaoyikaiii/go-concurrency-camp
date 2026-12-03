# L1-15　两个生产者共用出口

两个生产者各送 10 个数到同一 channel，由另一个 goroutine 消费。规定谁有权关闭共享出口。

## 本地任务

Combine 启动两个生产函数，允许二者同时发送到同一 channel。生产者只发送，等两者结束后封口。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/01-goroutines-and-channels.zh-CN.md#l1-15)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 单个生产者能否知道另一个已写完？
2. 故意让第二个生产者最后才开始发送。
3. 把公共出口的关闭权交给能观察两个生产者都返回的一方。

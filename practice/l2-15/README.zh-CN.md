# L2-15　有容量上限的阻塞队列

实现入队、出队和大小查询。队列已满时等待空位，队列为空时等待元素。用 Go 重做平台的并发接口。

## 本地任务

Bounded 是容量至少 1 的 FIFO。Put 满时等待，Get 空时等待。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/02-shared-state.zh-CN.md#l2-15)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 一次出队给谁制造了继续执行的条件？
2. 在容量 1 的队列上依次安排两个写者。
3. 分别表示空和满两种等待状态。

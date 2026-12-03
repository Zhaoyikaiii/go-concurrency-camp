# L2-14　可关闭的 FIFO 队列

用 sync.Cond 实现 Push、Pop、Close。队列为空时 Pop 等待，关闭后先取尽剩余数据，再报告关闭。

## 本地任务

Queue 支持 Push、Pop、Close。Pop 等待数据，关闭后排空并返回 false，关闭后的 Push 返回 false。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/02-shared-state.zh-CN.md#l2-14)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 哪些变化会让等待者有事可做？
2. 先关闭带积压的队列，再关闭空队列。
3. 把关闭也纳入等待谓词，并通知所有可能受影响的读者。

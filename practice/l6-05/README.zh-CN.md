# L6-05　给 channel 建一个条件变量模型

用锁、条件变量和队列实现 Send、Receive，在正容量下支持缓冲，容量为零时进行收发交接。

## 本地任务

用条件变量实现整数 Channel。正容量提供 FIFO 缓冲，容量 0 时 Send 必须和一次 Receive 会合。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/06-synchronization-puzzles.zh-CN.md#l6-05)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 容量 0 时条件“队列未满”会成立吗？
2. 只启动发送者，确认在接收者出现前不能返回。
3. 缓冲模式和握手模式需要分别定义完成条件。

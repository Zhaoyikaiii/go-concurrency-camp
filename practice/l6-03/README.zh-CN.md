# L6-03　只用 channel 实现一次执行

为多个调用者实现 Do(f)，协调原语只用 channel。考虑 f 正在执行时新调用者看见的状态。

## 本地任务

只用 channel 实现 NewOnce 与 Do。Do 返回时首次执行的回调已结束。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/06-synchronization-puzzles.zh-CN.md#l6-03)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 领到执行权和观察到完成需要同一种信号吗？
2. 在回调内暂停，启动第二名调用者。
3. 一份状态负责选定执行者，另一份负责通知完成。

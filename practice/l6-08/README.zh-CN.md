# L6-08　用原子指令做自旋锁与 TryLock

用原子布尔状态实现 Lock、Unlock，再添加只尝试一次的 TryLock。

## 本地任务

用原子操作实现零值可用的 SpinLock。TryLock 持有时必须立即失败。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/06-synchronization-puzzles.zh-CN.md#l6-08)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 从未持有变为持有时，哪个步骤要原子完成？
2. 先从同一 goroutine 连续尝试两次。
3. 区分一次尝试与循环等待的实现。

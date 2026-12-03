# L6-01　可重复使用的屏障

让固定的 N 个参与者重复执行多轮任务，每轮开始下一阶段前都要等本轮所有人。

## 本地任务

Barrier.Wait 是可复用的 n 方屏障。连续多轮运行时，前一轮的许可不能用于下一轮。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/06-synchronization-puzzles.zh-CN.md#l6-01)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 等待者如何识别自己属于哪一轮？
2. 让一个人总是比同伴更快进入下一轮。
3. 给轮次一个可观察的编号或独立的通知。

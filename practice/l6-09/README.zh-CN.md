# L6-09　从自旋锁推广到计数信号量

用原子计数协调多个许可的竞争，尝试获取时要防止可用数变成负数。

## 本地任务

SpinSemaphore 以原子计数提供 TryAcquire、Acquire 和 Release。TryAcquire 只尝试获取正的可用余额。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/06-synchronization-puzzles.zh-CN.md#l6-09)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 先读计数再单独减一能防止透支吗？
2. 在只剩一份许可时并发争夺。
3. 把余额检查和递减放在同一次有条件的更新里。

# L5-04　读锁重入时遇到写者

一个读者持着 RLock 调用另一段会再次 RLock 的代码，同时有写者排队。分析该执行顺序。

## 本地任务

ReadState.Read 把当前值交给 callback；写者必须能在回调内更新，同一实例可再次读取。Write 安全替换 int 值。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/05-debugging-and-measurement.zh-CN.md#l5-04)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 对外回调是否可能运行另一个需要写锁的操作？
2. 在第一个读回调中等待写者完成。
3. 决定获取快照与调用用户代码之间的锁边界。

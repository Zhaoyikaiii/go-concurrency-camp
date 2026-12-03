# L6-02　可尝试获取的读写锁

从自制读写锁出发，给写者和读者分别实现立即返回的 TryWriteLock、TryReadLock。

## 本地任务

TryRW 的零值可用。TryRead 与 TryWrite 只尝试一次，成功者必须调用对应的释放方法。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/06-synchronization-puzzles.zh-CN.md#l6-02)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 需要把哪几种持有状态区分开？
2. 两个读者分别退出时，每一步尝试写锁。
3. 尝试与登记成功必须是一个不可分割的动作。

# L6-06　由读者与写者共享资料室

设计多个读者可同时读、写者独占的协议，然后尝试在连续读流下保证已排队的写者取得机会。

## 本地任务

实现 Room 的 Read、Write 回调入口。多个读者可同时执行，写者独占；在题解笔记中说明持续有读者时的公平性。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/06-synchronization-puzzles.zh-CN.md#l6-06)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 只用一把独占锁能满足读者并行吗？
2. 让第二个读者在回调内放行第一个读者。
3. 将权限授予与实际读写区间对应起来。

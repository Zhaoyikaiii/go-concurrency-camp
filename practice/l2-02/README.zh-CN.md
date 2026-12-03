# L2-02　用原子操作累加

实现单个整数的并发加法和读取，所有访问保持同一种同步方式。

## 本地任务

用 sync/atomic 实现零值可用的 Total。Add 支持负数，Load 返回当前总数。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/02-shared-state.zh-CN.md#l2-02)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 加法是一次操作还是读、改、写三步？
2. 把正数和负数更新交错，先计算串行总和。
3. 统计字段的每一条读写路径都要走原子操作。

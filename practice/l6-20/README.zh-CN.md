# L6-20　分组共用容量有限的通道

同一时段只允许同类进入卫生间，容量为三。再为另一类持续排队的情况加入防饥饿策略。另做容量为五的双向绳桥变体。

## 本地任务

Passage.Use 限同一组并发占用且人数最多 capacity。两组分别为 0 和 1，回调返回时释放。持续流量时的公平性作为扩展。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/06-synchronization-puzzles.zh-CN.md#l6-20)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 当前组的名额与下一组的等待分别由什么状态表示？
2. 让同组二人协作，再加入另一组。
3. 先验证容量和互斥，再明确换组策略。

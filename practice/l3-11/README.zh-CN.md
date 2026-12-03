# L3-11　固定数量的 worker

只启动 W 个工作 goroutine，从同一个任务队列取作业，收齐后结束。实现按提交次序交付结果的进阶版。

## 本地任务

用 Pool 实现固定大小的工作池（worker pool）。w 个 worker 处理整型任务，w>=1。可并行的工作应填满可用名额，返回值按提交顺序排列。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/03-pipelines-and-workers.zh-CN.md#l3-11)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 峰值并发取决于 worker 数，还是任务数量？
2. 先卡住所有已开始的工作，再数已开始的条目。
3. 分配任务和放回结果时都带上原索引。

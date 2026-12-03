# L5-07　等待组与满队列互等

让 worker 向无缓冲或小容量结果队列发送，主程序先 Wait 再接收。用等待关系解释为何在某些容量下会卡住。

## 本地任务

CollectWorkers 让每个 worker 把自己的 ID 送入容量 capacity 的结果队列，全部收齐后返回。允许无缓冲。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/05-debugging-and-measurement.zh-CN.md#l5-07)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 主程序在等 worker 时，谁在从结果队列里收？
2. 把容量依次调成 0、1、2。
3. 让收集与发送重叠，最后一个发送者结束后再封口。

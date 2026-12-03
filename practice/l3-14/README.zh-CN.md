# L3-14　带错误的数据流

让生成阶段产生正常值或单项错误，下游分别累计数值与错误条数。

## 本地任务

Reduce 接收 Result 流。Err 非空的项只计失败数，其他项的 Value 加入总和，报告两者。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/03-pipelines-and-workers.zh-CN.md#l3-14)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 错误属于整个管道，还是只属于一条记录？
2. 把错误放在第一个成功值和最后一个成功值之间。
3. 消费者需要一直读到输入终止。

# L3-10　扇出到不同速度的消费者

用不同策略把一个流分给多个输出。一种按轮次分发，一种交给当前就绪者。

## 本地任务

Dispatch 将值送往两个接收端。roundRobin 为真时先左后右轮转，否则送到任一就绪者。调用者拥有输出通道。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/03-pipelines-and-workers.zh-CN.md#l3-10)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 两种分发策略分别允许哪个发送分支就绪？
2. 把一个输出设为 nil，另一个留有缓冲。
3. 在有序分发和就绪分发中分别保留必要状态。

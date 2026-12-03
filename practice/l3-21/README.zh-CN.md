# L3-21　展平 channel 的 channel

实现 bridge，按收到的内层流依次转发到同一出口。

## 本地任务

Bridge 按顺序展开 channel 的 channel，取消时可打断等待外层流、内层流或消费者。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/03-pipelines-and-workers.zh-CN.md#l3-21)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 嵌套的两个读取动作都能等多久？
2. 让当前内层流永久不来数据，再取消。
3. 逐个检查每一个可能阻塞的位置。

# L3-24　玩家退出后禁用该输入

同时监听四个玩家的动作流，玩家关闭流即离场。只剩一人时结束本局。

## 本地任务

LastPlayer 监听多个玩家的动作与关闭信号，消耗动作并返回仅剩的玩家索引。输入至少有一个玩家。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/03-pipelines-and-workers.zh-CN.md#l3-24)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 已经离场的玩家还能被重复计数吗？
2. 让其中两人空流关闭，另一人先发动作再离场。
3. 把数据与关闭事件分开处理，移除已经结算的输入。

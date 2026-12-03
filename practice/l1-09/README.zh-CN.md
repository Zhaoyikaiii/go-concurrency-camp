# L1-09　三个回调按序执行

分别从三个 goroutine 调用 first、second、third。设计协调方式，无论先启动谁都按指定顺序执行回调。

## 本地任务

NewOrder 返回三个方法可并发调用的协调器。每个方法在前序回调完成后才执行自己的回调，每场每种角色各调用一次。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/01-goroutines-and-channels.zh-CN.md#l1-09)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 哪个事件说明前一步的回调已经执行完？
2. 先启动第三个方法，验证它此刻不能写日志。
3. 为相邻步骤传递完成通知。

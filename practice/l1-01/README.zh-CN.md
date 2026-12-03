# L1-01　等两个计数器各自结束

启动两个 goroutine。一个从 0 数到 100，另一个从 100 数到 0，输出里标明各自的身份。让 main 等两个都完成。

## 本地任务

CountBoth(n, emit) 同时启动 up 和 down 两个计数任务，分别从 0 到 n、n 到 0 调用 emit。两方都结束后才返回。n 非负。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/01-goroutines-and-channels.zh-CN.md#l1-01)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 谁负责等待两个计数任务？
2. 让向上的第一个回调等待向下的第一个回调，观察串行实现会停在哪里。
3. 先登记两项工作，再启动它们，把等待放在函数返回前。

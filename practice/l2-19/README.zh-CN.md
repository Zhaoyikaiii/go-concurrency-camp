# L2-19　卡车还有多少货位

为一组卡车实现 Load、Free 和 Close。由一个 goroutine 独占状态，各调用者通过带回复地址的消息请求操作。

## 本地任务

Tracker 通过消息管理车辆空位。Load 只在车辆存在且容量足够时成功，Free 返回空位和存在标志；Close 可重复，之后查询返回 false。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/02-shared-state.zh-CN.md#l2-19)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 装货与关闭同时到达时，哪一方有权回复？
2. 令多个请求同时装最后一个货位。
3. 为发送请求和等待回复两个位置都考虑停机。

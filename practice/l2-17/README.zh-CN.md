# L2-17　尝试等任务组清空

给自制等待组增加 TryWait，用布尔结果表达此刻任务是否全部完成，同时保留阻塞式 Wait。

## 本地任务

实现零值可用的 Group。Add 在新一轮开始前登记数量，Done 减一。TryWait 立即返回当前是否清零，Wait 会等待。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/02-shared-state.zh-CN.md#l2-17)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 查询此刻的状态需要阻塞吗？
2. 登记两项，只完成一项后同时观察两个接口。
3. 从同一份受保护计数派生查询和唤醒。

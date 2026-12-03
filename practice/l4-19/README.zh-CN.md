# L4-19　按任务权重分配许可

小任务和大任务一次需要不同数量的许可，实现成组获取与归还。

## 本地任务

Weighted.Acquire(n) 要一次取得完整权重，Release(n) 可归还部分已持有许可。每次请求的权重均在容量内。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/04-cancellation-and-limits.zh-CN.md#l4-19)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 拿着半份许可等待剩余许可会怎样？
2. 容量 5、已用 3，再请求 3。
3. 在一次受保护的状态变化中扣除整个权重。

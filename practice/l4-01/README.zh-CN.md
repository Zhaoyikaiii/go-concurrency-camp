# L4-01　给接收操作加期限

实现带超时的接收，再写一个连续接收直到绝对截止时间的版本。

## 本地任务

ReceiveUntil 收取输入直到 channel 关闭或绝对截止时间到达。持续来值不会延长期限。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/04-cancellation-and-limits.zh-CN.md#l4-01)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 期限属于每个值还是整次调用？
2. 在截止前两次发值，检查返回时刻。
3. 从同一个绝对时刻计算剩余预算。

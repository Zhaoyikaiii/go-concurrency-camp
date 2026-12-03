# L1-10　两边都完成第一步再继续

A、B 各有前后两步。允许两个前置步骤以任意顺序执行，任意后置步骤都必须等对方的前置步骤。

## 本地任务

Rendezvous 为两个参与者提供 Meet，先运行各自的 before，等双方的 before 都返回再执行 after。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/01-goroutines-and-channels.zh-CN.md#l1-10)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 每个参与者需要知道哪两个前置事件？
2. 只放行 A 时记录日志，检查它停在 before 和 after 的哪一侧。
3. 把登记到达和等待他人分成两个动作。

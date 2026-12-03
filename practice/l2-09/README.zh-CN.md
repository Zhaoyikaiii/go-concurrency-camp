# L2-09　双账户转账

实现 Transfer，并保持每次转账对两个账户的修改一致。让 A→B 和 B→A 的转账同时发生。

## 本地任务

NewBank 复制初始余额。Transfer 在两个有效且不同的索引间转账，余额不足或金额为负则拒绝，Balances 返回快照。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/02-shared-state.zh-CN.md#l2-09)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 是两笔独立操作，还是一笔同时修改两处的交易？
2. 比较 A→B 和 B→A 的加锁顺序。
3. 先用最小的正确临界区实现守恒，再考虑细化锁。

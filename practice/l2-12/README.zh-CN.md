# L2-12　条件满足再提款

存款者每次加 10，提款者每次需要 50。让提款者在余额不足时等待，并在醒来后重新判断。

## 本地任务

Wallet 初始余额为 0。Deposit 存入正数，Take 在余额不足时等待，成功时一次扣除所需金额。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/02-shared-state.zh-CN.md#l2-12)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 被唤醒是否保证余额一定足够？
2. 分两次存入 40 和 10，观察提款完成时刻。
3. 等待条件的检查和扣款需要在同一保护区内。

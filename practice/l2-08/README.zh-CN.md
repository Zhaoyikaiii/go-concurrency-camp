# L2-08　账户开立、存取与销户

让多个调用者共享一个账户。提交取款时把余额检查和扣款作为一次操作，并处理同时销户的情形。

## 本地任务

NewAccount 以非负余额开户；Withdraw 拒绝透支、负数或销户后的操作，Close 只成功一次，Balance 可查询最后余额。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/02-shared-state.zh-CN.md#l2-08)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 检查余额到扣款之间能插入另一次取款吗？
2. 用两个各取 80 的请求争夺 100 的余额。
3. 把余额和账户是否开放视为一个整体。

# L2-18　由一个 goroutine 管理账户

GoPL 9.1 的账户由专属 goroutine 保管余额。扩展 Withdraw，让并发提款者分别收到自己的成功或失败结果。

## 本地任务

OwnerAccount 用专属 goroutine 管理余额。Withdraw 通过每个请求自己的回复获得结果；Close 等待管理者退出，之后 Withdraw 返回 false。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/02-shared-state.zh-CN.md#l2-18)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 共享一个回复通道怎样确保回答回到正确请求？
2. 交错发送能满足与不能满足的提款额度。
3. 把回复地址作为请求的一部分交给余额拥有者。

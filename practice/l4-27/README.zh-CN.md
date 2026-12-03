# L4-27　只拿前 100 个奇数

固定数量的 worker 持续产生候选数。主程序收齐 100 个奇数后通知所有 worker 停止。

## 本地任务

FirstOdds 启动 workers 个工作者重复调用 next，返回最先接收的 count 个奇数并让所有工作者退出。next 可并发调用。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/04-cancellation-and-limits.zh-CN.md#l4-27)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 拿满配额后正要发送的工作者能看到结束吗？
2. 将配额变成零，再尝试一百项。
3. 等待退出之前先让所有阻塞交付都能离开。

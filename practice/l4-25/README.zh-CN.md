# L4-25　按数量或等待时间攒批

满 size 项立即发送一批，从本批第一项开始计时，超时则发送不足一批的项目。

## 本地任务

Batch 从每批首项起计时，满 n 项、超时或输入关闭时输出非空批，ctx 取消时结束。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/04-cancellation-and-limits.zh-CN.md#l4-25)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 这一批的时钟从哪条消息开始？
2. 空闲一小时后只送一项，观察何时结批。
3. 输出后重置计时和切片所有权，避免下一批覆盖上一批。

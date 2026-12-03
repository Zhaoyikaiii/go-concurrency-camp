# L4-17　能感知取消的 Reader

为 io.Reader 增加 context 检查，在下一次 Read 开始时阻止进一步读取，并保持底层返回的字节数和错误。

## 本地任务

Reader 包装 io.Reader。每次 Read 前若 ctx 已取消，立即返回 (0,ctx.Err())；否则透传底层结果。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/04-cancellation-and-limits.zh-CN.md#l4-17)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 取消发生在读取之前还是已经开始以后？
2. 读走一个字节后取消，检查底层还剩几个字节。
3. 在进入底层 Read 的边界检查 context。

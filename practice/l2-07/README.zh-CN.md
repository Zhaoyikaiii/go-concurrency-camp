# L2-07　并发读写的 I/O 用量表

给 io.Reader 和 io.Writer 加计量层，分别统计成功传输的字节数与调用次数。按 Go 题面的接口实现读取统计。

## 本地任务

NewMeter 包装 io.Writer，Write 透传底层 n 和 err，Stats 一致地返回已写字节数、调用次数。读端是原题的对称扩展。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/02-shared-state.zh-CN.md#l2-07)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 短写发生时计的是请求长度还是实际字节数？
2. 让底层每次只写两个字节。
3. 把本次调用产生的两项统计一起提交。

# L3-09　多路汇入一个出口

实现 Merge，把任意多个输入 channel 的消息转发到一个输出。所有输入结束后才能关闭输出。

## 本地任务

Merge 同时转发所有输入，保留每个输入内部的顺序。全部耗尽后关闭输出，支持零个输入。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/03-pipelines-and-workers.zh-CN.md#l3-09)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 慢的第一路是否会挡住已就绪的第二路？
2. 只向最后一个输入发送，其他输入保持打开。
3. 多名转发者共用出口时需要单一的关闭者。

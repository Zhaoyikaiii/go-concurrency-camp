# L5-02　一个 nil channel，三种操作

推演对 nil channel 发送、接收和关闭时的行为，再分析 goroutine 启动时参数求值与随后赋值之间的关系。

## 本地任务

TryRead 是诊断用的非阻塞探针。返回状态 nil、waiting、closed 或 value；仅 value 时交付元素。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/05-debugging-and-measurement.zh-CN.md#l5-02)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. nil 和空但开放，阻塞现象相同，身份相同吗？
2. 分别观察这两类 channel 和一个已关闭的 channel。
3. 区分通道值、接收是否就绪以及接收的 ok。

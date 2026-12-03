# L1-02　用 channel 取回计算结果

让子 goroutine 计算两个整数的和，通过无缓冲 channel 交给调用方。

## 本地任务

Sum 立即返回一个无缓冲的只读 channel，后台发送一次整数和后关闭。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/01-goroutines-and-channels.zh-CN.md#l1-02)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 调用者何时才有机会接收？
2. 如果在 Sum 返回前就发送，无缓冲通道的另一端此时在哪里？
3. 让创建通道的一方返回读端，发送与关闭放在同一项后台工作中。

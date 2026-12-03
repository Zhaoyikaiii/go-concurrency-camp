# L1-16　两个出口分别关闭

两个生产者各有自己的 channel。用一个 for-select 循环读取，并把来源与数字一起记录。

## 本地任务

CombineTagged 各读一个独立的输入，左侧标记 0，右侧标记 1，二者耗尽后关闭输出。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/01-goroutines-and-channels.zh-CN.md#l1-16)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 一个 channel 结束之后，它的接收分支还会就绪吗？
2. 先关掉一边，让另一边延迟发送。
3. 用本地状态分别记录两个输入的存活状态。

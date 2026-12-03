# L1-12　最先就绪的输入

用 select 等待两个 channel 中任意一个有值，返回收到的值。

## 本地任务

First 在两个输入中接收一个就绪值，允许一边为 nil。至少一边将交付值。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/01-goroutines-and-channels.zh-CN.md#l1-12)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. nil 输入对选择分支意味着什么？
2. 分别让左、右两边成为唯一就绪的输入。
3. 把两个接收动作放进同一次选择。

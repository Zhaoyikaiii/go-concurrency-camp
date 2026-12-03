# L2-13　唤醒所有等待者

多个 goroutine 等待配置数据出现。用条件变量通知它们读取同一次更新，并处理晚到的读者。

## 本地任务

Config 是一次发布的字符串。Wait 阻塞到 Publish(value)，所有早到与晚到的读者都取得同一个值。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/02-shared-state.zh-CN.md#l2-13)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 通知已经发出之后才来的读者看什么？
2. 让三个早到、一名晚到，分别记录结果。
3. 将已发布的状态与广播事件配合使用。

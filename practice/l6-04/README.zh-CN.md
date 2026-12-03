# L6-04　只用 channel 等待任务组

按给定接口实现登记数量、Done 和 Wait 的单轮 Group，明确等待者与最后一个完成者之间的同步。

## 本地任务

用 channel 实现单轮 CountDown。NewGroup 注册初始计数，每次 Done 完成一项，全体 Wait 调用者在归零时可返回。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/06-synchronization-puzzles.zh-CN.md#l6-04)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 计数到零的通知是否只会被第一位读者消费？
2. 同时启动两个等待方，再让一个等待方晚到。
3. 选择可以唤醒所有当前和未来等待者的消息语义。

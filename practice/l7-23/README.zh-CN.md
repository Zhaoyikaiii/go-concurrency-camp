# L7-23　把 MapReduce 任务分给进程

完成 MIT 6.5840 Lab 1。协调者并发处理 worker 的任务申请、完成报告和任务重派。

## 本地任务

本地里程碑：实现 MapReduce 协调器的任务租约。Assign 按任务号分配未完成且未被有效租用的任务，到期可重派。Finish 只接受该任务当前发放的尝试编号，成功一次。原课程的多进程、RPC 和完整验收见题源。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/07-projects-and-labs.zh-CN.md#l7-23)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 把待分配、已租用和已完成三种状态画出来。
2. 每次重派同一任务时改变尝试标识。
3. 判断完成时同时核对任务、尝试号和当前状态。

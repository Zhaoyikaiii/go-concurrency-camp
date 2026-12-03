# L7-26　Raft 的重启与快照

继续 Lab 3C、3D。让节点重启时恢复必要状态，用快照压缩历史，并支持落后节点追赶。

## 本地任务

本地里程碑：Log 的初始快照索引为 0，第一项日志索引为 1。Append 追加一项，Snapshot 压缩到指定的现有索引并保存对应任期和状态。Image 导出独立的持久化镜像，Restore 恢复，拒绝重复或越界的压缩。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/07-projects-and-labs.zh-CN.md#l7-26)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 画出全局索引与压缩后切片下标的关系。
2. 持久状态需要包含快照覆盖的最后索引和任期。
3. 导出和恢复时分别检查切片的底层存储是否被共享。

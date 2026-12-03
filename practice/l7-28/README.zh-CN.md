# L7-28　并发迁移分片

完成 Lab 5A–5C，在服务请求的同时迁移分片。使控制器中断后可以恢复，并允许多个控制器竞争变更配置。

## 本地任务

本地里程碑：Shard 按递增 epoch 安装分片快照，重复安装同一 epoch 成功且幂等，旧 epoch 被拒绝。Put 只接受当前 epoch；Get 查询活动分片。安装后状态独立于调用者的快照。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/07-projects-and-labs.zh-CN.md#l7-28)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 为迁移记录可比较的配置版本。
2. 同版本重试到达时，本地可能已经接受了新写入。
3. 让版本判断、替换快照和业务写入共享同一个一致性边界。

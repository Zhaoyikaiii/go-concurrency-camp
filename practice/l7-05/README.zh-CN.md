# L7-05　空闲连接的清理

先让回声服务在 10 秒未收到输入后断开，再为聊天服务实现各客户端独立的空闲计时。

## 本地任务

IdleSet 保存每个客户端最近的活动时间。Touch 登记或续期，Expire(now,ttl) 删除沉默至少 ttl 的客户端并按名称返回被删除的集合。时间由调用者传入。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/07-projects-and-labs.zh-CN.md#l7-05)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 先确定截止点等于 now 时的行为。
2. 每个客户端保存自己的最近活动时间。
3. 让判断和删除在同一份受保护的状态上完成。

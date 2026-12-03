# L7-22　并发连接池的借还

按上限管理可复用连接，支持等待借用、归还和关闭。用可注入的工厂模拟连接，避免依赖外部数据库。

## 本地任务

Pool 管理固定正数上限的连接，用整数 ID 表示连接。Borrow 在耗尽时可等待归还或 context 取消，Release 归还，Close 唤醒等待者并拒绝后续借用。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/07-projects-and-labs.zh-CN.md#l7-22)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 画出容量为一时的借出、等待和归还顺序。
2. 等待时同时观察资源可用、池关闭和调用者取消。
3. 关闭后仍可能有人归还已借连接，给这种情况定义清理行为。

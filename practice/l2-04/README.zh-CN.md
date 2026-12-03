# L2-04　事件计数与独立快照

按键累计事件，Snapshot 返回一份可由调用者修改的计数表。

## 本地任务

Stats 的零值可用，Inc 按键计数，Snapshot 返回可被调用者自由修改的独立快照。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/02-shared-state.zh-CN.md#l2-04)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 锁解除后，返回的 map 由谁拥有？
2. 修改一个旧快照，再读取当前计数。
3. 为快照划一段边界一致的复制区间。

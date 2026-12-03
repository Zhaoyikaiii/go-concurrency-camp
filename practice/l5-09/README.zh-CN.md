# L5-09　只锁写入的 map

审查自制 Map 的 Get、Put、Len。设计读者循环调用 Len、写者持续 Put 的测试。

## 本地任务

Registry 的零值可用。Put 和 Len 并发安全，Len 必须统计不同键。运行普通测试与 -race。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/05-debugging-and-measurement.zh-CN.md#l5-09)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 内建 len 读取的内部状态会被谁写入？
2. 在写入期间令其他 goroutine 不断取长度。
3. 对所有访问 map 的路径使用一致的同步。

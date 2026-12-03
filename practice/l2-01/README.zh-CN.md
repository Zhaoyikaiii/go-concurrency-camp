# L2-01　并发计数器

给计数器提供 Inc 和 Value，使用互斥锁，允许许多 goroutine 同时访问。

## 本地任务

Counter 的零值可使用。Inc 加一，Value 可在写入同时调用。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/02-shared-state.zh-CN.md#l2-01)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 所有访问保护的是同一个计数器吗？
2. 运行 -race，对照 Inc 和 Value 两条访问路径。
3. 让读和写遵循同一种互斥约定。

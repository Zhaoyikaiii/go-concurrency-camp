# L2-06　使用 sync.Map 的零值

用 sync.Map 存取多个 goroutine 写入的键，并解释中文小测里调用 Len 的程序能否编译。

## 本地任务

用 sync.Map 实现零值可用的 Registry，支持 Put、Get 和 Delete，不存在时返回 (0,false)。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/02-shared-state.zh-CN.md#l2-06)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 如何显式区分没有这个键与值等于零？
2. 多次覆盖同一个键并删除一次。
3. 检查 Load 的两个返回值，再决定何时做类型断言。

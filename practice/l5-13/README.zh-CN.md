# L5-13　意外共享的错误变量

从官方竞态检测文档的文件写入例子出发，找出两个 goroutine 对同一 err 的操作，重写各自的错误路径。

## 本地任务

WriteBoth 并发写入两个 io.Writer，对每个返回独立的错误，保持输入顺序。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/05-debugging-and-measurement.zh-CN.md#l5-13)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 闭包里的 err 属于哪次写入？
2. 使两次写入逆序完成，并返回不同错误。
3. 为每项工作保留独立的局部结果。

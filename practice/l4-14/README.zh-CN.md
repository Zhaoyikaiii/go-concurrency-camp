# L4-14　首个错误取消同组任务

并发执行一组接受 context 的函数。有函数失败时通知其他任务，等待全体退出后返回首个错误。

## 本地任务

FirstError 并发启动接受 context 的任务。首个错误触发取消，返回前等待其他任务收尾。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/04-cancellation-and-limits.zh-CN.md#l4-14)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 返回的错误应来自失败者还是随后被取消者？
2. 让先失败的任务等同伴都准备好再返回。
3. 分开记录错误、广播取消和等待完成三步。

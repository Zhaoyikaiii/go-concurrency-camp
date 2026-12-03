# L4-08　让现成函数超时返回

把一个不接受 context 的函数包成限时调用。说明调用方先返回时，底层工作如何结束。

## 本地任务

WithTimeout 包装不接受 context 的函数。超时返回 context.DeadlineExceeded，之后底层函数若结束，结果交接不得泄漏 goroutine。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/04-cancellation-and-limits.zh-CN.md#l4-08)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 调用方先离开时，谁还会接收结果？
2. 让底层在调用方返回后才完成。
3. 为晚到的结果设计不依赖调用方继续接收的出口。

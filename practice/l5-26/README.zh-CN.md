# L5-26　用执行跟踪还原一次停顿

从 Go 执行跟踪案例改编。记录小型工作池的一次运行，让一个任务受 channel 控制停住再继续。

## 本地任务

Trace 将执行 work 的区间记录为 Go 二进制执行跟踪，输出到 w，结束追踪后才返回，供 go tool trace 打开。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/05-debugging-and-measurement.zh-CN.md#l5-26)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

通过后，运行 `go test -count=1 -run TestTraceFile -args -camp.trace=trace.out` 保存这一次工作产生的跟踪，再用 `go tool trace trace.out` 查看 goroutine 的执行顺序。

## 分步提示

1. 跟踪记录能同时存在几份？
2. 只包住一次可控的阻塞和唤醒。
3. 保证停止跟踪发生在调用者读取完整输出之前。

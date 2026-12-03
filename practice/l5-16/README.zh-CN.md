# L5-16　用虚拟时间测截止时刻

在 testing/synctest.Test 中测试 context 的截止时间，用 Wait 等待已触发的异步工作稳定下来。

## 本地任务

After 从 parent 派生一个带截止时间的 context，并返回主动取消函数。到达 d 前保持活跃，到点报告 DeadlineExceeded；父级或调用者提前取消则报告 Canceled。测试使用虚拟时间，无需真实等待。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/05-debugging-and-measurement.zh-CN.md#l5-16)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 虚拟时钟前进与异步工作执行完之间还差什么？
2. 比较截止前一纳秒与恰好到点。
3. 分别触发提前取消与自然到期，检查 Err 的语义。

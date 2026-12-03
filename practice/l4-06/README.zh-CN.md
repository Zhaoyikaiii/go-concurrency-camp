# L4-06　从无限流只取 n 项

实现 repeatFn 和 take。前者按需调用函数，后者最多交付 n 项，调用方负责结束剩余工作。

## 本地任务

Repeat 连续调用 fn 产生值，Take 最多交付 n 个值；调用者在拿够后显式取消上游。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/04-cancellation-and-limits.zh-CN.md#l4-06)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 拿够三条后，谁知道上游还在生产？
2. 先对永不来值的输入取零项。
3. 分别定义下游停止消费和上游停止生成的时刻。

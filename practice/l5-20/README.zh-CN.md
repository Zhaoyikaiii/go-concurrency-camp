# L5-20　消息经过 N 级要多久

GoPL 9.4 要求构建任意长度的 goroutine 流水线，测量单个值经过全部阶段的时间和资源开销。

## 本地任务

Stages 让 value 经过 n 级消息转发，每级加一；返回前所有本轮阶段可结束。用 benchmark 测不同链长。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/05-debugging-and-measurement.zh-CN.md#l5-20)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

普通测试通过后，在本目录运行 `go test -run '^$' -bench . -benchmem`。记录每组规模的耗时和分配次数。

## 分步提示

1. 测到的是建链开销还是逐跳通信？
2. 比较零级、一级和 256 级。
3. 记录每次基准覆盖的工作，再解释耗时。

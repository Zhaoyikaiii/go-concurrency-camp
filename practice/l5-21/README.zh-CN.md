# L5-21　两个无缓冲通道的吞吐量

GoPL 9.5 中两端通过两个无缓冲 channel 不断交换 ping 和 pong。编写可重复的基准。

## 本地任务

Ping 用两条无缓冲 channel 往返 n 轮，每完成一整次往返调用一次 ack。返回时双方停止。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/05-debugging-and-measurement.zh-CN.md#l5-21)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

普通测试通过后，在本目录运行 `go test -run '^$' -bench . -benchmem`。记录每组规模的耗时和分配次数。

## 分步提示

1. 你统计的单位是一条消息还是一次往返？
2. 让 n=1，标出两次交接各自的位置。
3. 计数放在第二次交接已完成的边界。

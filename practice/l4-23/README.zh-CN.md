# L4-23　漏桶与过载

实现定速处理的有界队列。在短时间收到大量请求时，明确排队容量和溢出返回值。

## 本地任务

Leaky 使用外部 ticks 驱动按节拍出队。Offer 满时返回 false，每个节拍至多处理一项，Close 终止后台工作。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/04-cancellation-and-limits.zh-CN.md#l4-23)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 有空位和有出队节拍是同一条件吗？
2. 先不发送任何节拍，连续提交三项。
3. 把接纳策略和实际处理速度分别测试。

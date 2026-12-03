# L4-26　免费用户的累计处理预算

先把单次免费处理限为 10 秒，再改为同一用户共享 10 秒预算，按各请求的实际处理时长求和。付费用户走独立路径。

## 本地任务

本地先完成并发预算账本。Reserve 为同一用户原子预留实际可用时长，付费用户全额获准。Refund 归还未用时长。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/04-cancellation-and-limits.zh-CN.md#l4-26)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 两个请求能否同时看见同一份剩余时间？
2. 四个请求各预留六秒，核对授予总和。
3. 区分预留、实际消耗与归还。

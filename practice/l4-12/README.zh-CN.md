# L4-12　最先返回的镜像请求

并发访问多个镜像，取最先返回的结果并取消其余请求。另做双站点竞速，加上全局超时。

## 本地任务

Fastest 启动所有镜像查询，返回最先完成的值，同时取消其他接受 context 的调用。空列表或父 context 取消返回错误。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/04-cancellation-and-limits.zh-CN.md#l4-12)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 一个返回值能使其他请求放弃什么工作？
2. 让快端先确认慢端已经启动。
3. 为本轮镜像查询派生共同的取消信号。

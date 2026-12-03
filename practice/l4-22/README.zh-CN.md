# L4-22　按键限流

给不同客户端独立分配配额。再做中文变体，同一个 IP 在三分钟窗口内只能成功一次。

## 本地任务

Limiter.Allow(key,now) 在一个窗口内每键仅成功一次，从该键上次获准时起计时。不同键独立。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/04-cancellation-and-limits.zh-CN.md#l4-22)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 查最近时间和记录新时间之间是否允许插队？
2. 让所有请求共享同一个假时间。
3. 给每个键的判断与更新提供单一生效点。

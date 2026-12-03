# L1-08　乒乓传数

两个 goroutine 通过一个无缓冲 channel 传递整数，每次接球都递增，到 10 时结束。

## 本地任务

PingPong 从 1 到 n 交替调用两个玩家的接球回调，玩家 0 先接球。n=0 时直接结束，返回后不再调用回调。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/01-goroutines-and-channels.zh-CN.md#l1-08)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 最后一个接球的人还需要把球发给谁？
2. 先模拟只有一球，再试两球。
3. 记录令牌归属，并让双方都能观察到比赛结束。

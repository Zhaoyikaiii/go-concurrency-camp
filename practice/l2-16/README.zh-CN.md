# L2-16　一次性集合点

实现 N 方屏障，每个参与者到达后等待，直到本轮所有人都已就位。

## 本地任务

NewBarrier(n) 建一个一次性集合点，n>=1。每名参与者调用一次 Arrive，全部到齐后都可返回。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/02-shared-state.zh-CN.md#l2-16)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 能放行全组的是哪一次到达？
2. 分别测一人组和三人组。
3. 最后一个参与者负责改变全体可观察的状态。

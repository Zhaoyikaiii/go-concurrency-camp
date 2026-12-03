# L2-20　两端排队配成舞伴

用两个等待队列配对领舞与跟舞。每人只能入场一次，缺少另一种角色时等待。

## 本地任务

Dance.Match(kind) 等到一个相反角色，双方才返回。kind 为 0 或 1，每次调用只配一对。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/02-shared-state.zh-CN.md#l2-20)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 某一方来了三人时可以发放几张入场券？
2. 先只安排同类，再逐个加入另一类。
3. 为每个配对只消耗两边各一名等待者。

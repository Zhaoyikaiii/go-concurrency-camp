# L6-28　红绿灯路口

两条路共用一个路口，初始为第一条路绿灯。用回调控制切灯与通行，仅在必要时切换。

## 本地任务

Light 初始为道路 1 绿灯。Cross(road,turn,pass) 协调切灯和过路，仅换道路时调用 turn。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/06-synchronization-puzzles.zh-CN.md#l6-28)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 判断灯色、切灯和进入路口之间可以被别人穿插吗？
2. 按 1、1、2、2、1 的道路顺序测试。
3. 先界定一次通行的完整保护区间。

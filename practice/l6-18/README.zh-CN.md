# L6-18　单车到多车过山车

先让一辆容量 C 的车满员发车、全员下车后再装客。再允许多车同时在轨道行驶。

## 本地任务

本地模拟多车站台。Board 装满一辆车才登记它的发车顺序。Unload 只允许最早发车的车卸客，并返回该车人数；拒绝时返回 0。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/06-synchronization-puzzles.zh-CN.md#l6-18)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 入轨道的顺序如何影响下客？
2. 让第二辆先申请卸客。
3. 记录发车顺序与每辆车的单独状态。

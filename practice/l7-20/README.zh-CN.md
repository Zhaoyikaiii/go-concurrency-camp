# L7-20　多个机器人共享一个房间

完成 Exercism Go 的第 2、3 步。让房间与机器人分别运行，通过 channel 报告移动、碰撞、日志和最终位置。

## 本地任务

Room 是宽×高的方格。Add 把唯一名称放到合法空位，Move 将机器人移动一个单位（上下左右）并原子检查边界与占用。Position 返回位置和是否存在。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/07-projects-and-labs.zh-CN.md#l7-20)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 把移动写成读取旧位置、验证目标、提交两个占用变化。
2. 两台机器人可能同时看见中间格是空的。
3. 为检查和提交取得同一个排他权，失败时保留原位置。

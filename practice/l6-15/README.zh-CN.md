# L6-15　多理发师、沙发与收银

处理 Hilzer 理发店的三把理发椅、四个沙发位和单个收银环节。顾客经历站立、候座、理发和付款。

## 本地任务

本地里程碑是 Hilzer 的准入和沙发调度。Enter(id) 限店内共 20 人，前四位入沙发，其他排站队。SeatNext 取沙发最早者并补位，Leave 释放店内名额。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/06-synchronization-puzzles.zh-CN.md#l6-15)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 人从沙发转到理发椅时，店内人数变化了吗？
2. 让第 21 人在前六人离开沙发后再次尝试。
3. 分别维护店内配额与两层排队顺序。

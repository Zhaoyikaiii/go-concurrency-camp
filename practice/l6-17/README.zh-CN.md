# L6-17　四人过河

两类乘客合乘四人船，允许同类四人或各两人。选出一位船长，所有同船乘客登船后才能开船。

## 本地任务

Boat.Board(kind,board,row) 让四人配成 4+0、0+4 或 2+2。每组四次 board 之后一名船长调用 row，再允许下一组登船。kind 为 A 或 B。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/06-synchronization-puzzles.zh-CN.md#l6-17)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 选好四人和四人都已登船是同一时刻吗？
2. 把每次开船也记作一个事件。
3. 先确定组员，再用组内集合点选出唯一船长。

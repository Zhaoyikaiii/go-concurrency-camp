# L6-25　公交到站时封闭本轮队列

一班车最多载 50 人。到站时已经等候的人可上车，开始登车后到达的人留给下一班。

## 本地任务

Stop.Arrive 登记乘客。Board(capacity, board) 在车辆到站时截取一批已经等待的乘客，依次回调；登车期间来的乘客留给下次。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/06-synchronization-puzzles.zh-CN.md#l6-25)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 登车回调运行时排队的人，属于哪一班？
2. 让第一个登车回调中再加入一名乘客。
3. 在一个确定的到站时刻划定本班名单。

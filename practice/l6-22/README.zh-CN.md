# L6-22　寿司吧满座后整桌离场

五个座位未满时可以补人，一旦坐满五人，直到这桌所有人离开才接待下一批。

## 本地任务

Bar.TrySeat 在可能时接纳一名顾客。座位一旦坐满，这一桌必须全部离开后才能再接纳。Leave 对应已占用的一席。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/06-synchronization-puzzles.zh-CN.md#l6-22)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 只知道当前人数能区分曾经满座与没有满过吗？
2. 对比第一次只坐四人和五人走掉一人。
3. 保存本桌是否已封席的状态。

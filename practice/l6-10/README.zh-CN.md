# L6-10　哲学家就餐

五个 goroutine 各需要左右两把叉子才能吃饭，协调拿取、进餐和归还。

## 本地任务

五位哲学家各调用 Eat(i,f)，占有叉 i 和 (i+1)%5 时才运行 f。互不相邻的哲学家可以同时进餐。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/06-synchronization-puzzles.zh-CN.md#l6-10)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 五人若都先拿左叉，谁还能拿齐两把？
2. 让 0 号与 2 号在回调里互相等待，检验是否过度串行化。
3. 为资源分配选定不会形成环路的规则。

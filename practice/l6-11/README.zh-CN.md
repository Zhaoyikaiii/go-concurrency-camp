# L6-11　拼出一分子水

两类 goroutine 分别调用氢、氧回调。每组三个回调必须恰好配成一个水分子。

## 本地任务

Water 的 H 与 O 方法分别提交一个原子回调。任意连续三个输出必须恰好有两个 H 和一个 O。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/06-synchronization-puzzles.zh-CN.md#l6-11)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 何时可以发放下一分子的第一张许可？
2. 先让所有氧到达，再加入氢。
3. 同时处理配比和组与组之间的边界。

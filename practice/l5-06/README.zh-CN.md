# L5-06　WaitGroup 跨轮复用

检查 Done 后重新 Add 与前一轮 Wait 返回的先后关系，构造两轮任务重叠的例子。

## 本地任务

Rounds 在每一轮执行 n 个任务，参数为轮号和工作号。上轮的所有回调返回后才允许下一轮开始。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/05-debugging-and-measurement.zh-CN.md#l5-06)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 新一轮的 Add 发生在上一轮 Wait 的哪一边？
2. 卡住上一轮最后一个回调。
3. 每轮明确一次登记、运行、等待的边界。

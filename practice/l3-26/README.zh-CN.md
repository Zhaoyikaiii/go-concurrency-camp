# L3-26　生成平方数，遇到阈值停下

实现平方数生成器和按照谓词截断的 TakeUntil，把记录、消费与停止信号接成一条流水线。

## 本地任务

Squares 返回从 1 起、值不超过 limit 的正整数平方序列；下游停读时可用 context 取消。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/03-pipelines-and-workers.zh-CN.md#l3-26)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 边界上的平方数属于保留还是舍弃的一边？
2. 用上限 8 和 9 比较。
3. 把停止信号传到可能仍然产生平方数的最上游。

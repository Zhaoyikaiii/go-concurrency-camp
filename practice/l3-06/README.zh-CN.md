# L3-06　并行字母频率

将多段文本拆给不同 goroutine，最后合并各自的频数。按 Go 题目的用例处理 Unicode、大小写及非字母。

## 本地任务

Frequency 按 Unicode 字母计数，将字母转为小写，忽略标点和数字。让每段输入独立统计，再合并。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/03-pipelines-and-workers.zh-CN.md#l3-06)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 局部计数器和最终计数器分别由谁修改？
2. 将同一个字母拆到两个字符串里并混入标点。
3. 尽量把写访问留在各自的 goroutine，最后聚合。

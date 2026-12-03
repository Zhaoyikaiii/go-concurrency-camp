# L3-27　并行映射再归约

将输入分给 N 个 worker 执行 map，再用给定函数从初始值累积成单个结果。

## 本地任务

MapReduce 用 n>=1 个 worker 运行 mapper，然后把所有结果与初始整数相加。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/03-pipelines-and-workers.zh-CN.md#l3-27)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 初始值应在每个 worker 里加一次还是总共一次？
2. 给空输入提供非零初始值。
3. 让局部计算与全局归约分别拥有数据。

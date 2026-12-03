# L5-22　矩阵乘法的并行收益

比较顺序矩阵乘法与按行并行版本，再用 WaitGroup 管理每行何时完成。

## 本地任务

Multiply 并发计算合法矩阵 A(m×k) 和 B(k×n) 的乘积，可为每一结果行分配单独工作者。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/05-debugging-and-measurement.zh-CN.md#l5-22)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

普通测试通过后，在本目录运行 `go test -run '^$' -bench . -benchmem`。记录每组规模的耗时和分配次数。

## 分步提示

1. 每个结果槽位有几个写者？
2. 用非方阵检验索引方向。
3. 让各行独立写入，再在返回点汇合。

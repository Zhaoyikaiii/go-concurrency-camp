# L5-19　CPU 密集任务怎样切分

GoPL 8.5 将 Mandelbrot 图像的计算按行或区域分给 worker。练习 9.6 继续改变 GOMAXPROCS。

## 本地任务

Rows 把像素计算分给 workers，返回从左到右、从上到下的结果。用本地 benchmark 改变 worker 数比较固定负载。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/05-debugging-and-measurement.zh-CN.md#l5-19)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

普通测试通过后，在本目录运行 `go test -run '^$' -bench . -benchmem`。记录每组规模的耗时和分配次数。

## 分步提示

1. 工作划分改变时输出布局应变化吗？
2. 先只算三列两行，人工核对行索引。
3. 固定输入和计算量，再测量不同并行度。

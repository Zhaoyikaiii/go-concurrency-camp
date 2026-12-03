# L3-02　按输入位置收结果

为每个 ID 并发调用 fetch，按原输入位置返回结果，保留重复 ID 的位置。

## 本地任务

FetchAll 为每个输入位置调用 fetch，保留顺序及重复项，返回后所有请求都结束。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/03-pipelines-and-workers.zh-CN.md#l3-02)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 结果对应的是 ID 还是输入位置？
2. 试试 A、B、A，故意让 B 最先完成。
3. 给每份工作保留提交时的索引。

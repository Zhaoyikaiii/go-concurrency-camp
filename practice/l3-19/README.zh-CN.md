# L3-19　合并两条有序流

把两个已经升序的 channel 合并为一条升序流。一个输入结束后继续输出另一个的尾部。

## 本地任务

MergeSorted 流式归并两条递增输入，保留重复值。一边耗尽时继续读取另一边。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/03-pipelines-and-workers.zh-CN.md#l3-19)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 每一路至少要保留几个候选值？
2. 让两个头部都为 4，再提前关闭其中一路。
3. 取出较小者后仅推进对应输入。

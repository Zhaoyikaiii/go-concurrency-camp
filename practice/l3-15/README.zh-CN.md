# L3-15　四路排序后归并

将一组整数分成四份，由不同 goroutine 分别排序，最终归并成一个有序结果。

## 本地任务

SortFour 用四份工作排序并归并整数，返回独立有序切片，妥善处理长度小于四的输入。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/03-pipelines-and-workers.zh-CN.md#l3-15)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 余数应该分到哪里？
2. 先对长度 1、3、5 画分段边界。
3. 并行排序完成的先后不能影响归并的依据。

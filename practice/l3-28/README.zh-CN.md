# L3-28　并发读取有序文件的前 m 行

每个 io.Reader 各给出一串已排序的行。并发读取，在全局字典序中取最前面 m 行。

## 本地任务

SortedHead 从各自已排序的文本读取器取全局最小的前 m 行，保留重复行。m=0 可立即返回，读取错误需要上报。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/03-pipelines-and-workers.zh-CN.md#l3-28)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 判断下一行的全局最小值，需要知道每个输入的什么信息？
2. 给一路空文件，另两路相同首行。
3. 取得足够行后，明确读取协程如何结束。

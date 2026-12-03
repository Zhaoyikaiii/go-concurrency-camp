# L3-13　聚合每个失败的任务

并发执行一组可能失败的下载。先实现等待全体后返回其中一个错误的版本，再收集全部错误。

## 本地任务

AllErrors 并发执行所有函数，等待结束，把每个失败纳入可由 errors.Is 查询的合并错误。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/03-pipelines-and-workers.zh-CN.md#l3-13)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 第一个错误发生时谁会收集后续错误？
2. 让最后完成的任务返回一个独有的哨兵错误。
3. 先区分等待全体和取消全体两种语义。

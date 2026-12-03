# L3-12　分批并行计算

将输入划成定长批次。批内并行，等整批完成再启动下一批。

## 本地任务

Batches 每批最多 n 项，批内并行。整批都结束后才能开始下一批，并按输入顺序交付结果。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/03-pipelines-and-workers.zh-CN.md#l3-12)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 有一个初始任务慢下来，下一批何时允许开始？
2. 用五项工作和批大小二查看最后一批。
3. 每批需要自己的完成边界。

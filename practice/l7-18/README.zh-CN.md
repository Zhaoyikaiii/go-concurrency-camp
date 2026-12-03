# L7-18　限时排空任务处理器

让 Submit 与 Shutdown 可以并发。停机后停止接单，排空已接任务，超出期限时取消仍在执行的处理函数。

## 本地任务

Processor 在后台执行接纳的任务。Submit 返回是否接纳。Shutdown 立即关闭入口，等待已接纳任务排空；若传入的 context 先结束，则取消任务的运行 context 并返回对应错误。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/07-projects-and-labs.zh-CN.md#l7-18)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 分开描述停止接入、等待已接纳任务、要求任务退出三个动作。
2. 先原子地关闭提交入口，再观察活跃数降为零。
3. 让任务使用处理器掌管的 context，排空截止时触发它。

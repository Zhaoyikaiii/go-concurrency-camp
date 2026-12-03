# L4-28　有上限地执行并汇总全部错误

用 maxParallel 限制同时运行的函数，并保留每项失败。处理完所有已提交工作后再返回聚合错误。

## 本地任务

LimitedErrors 同时最多运行 n 个函数。单项失败仍处理剩余任务，所有错误可由 errors.Is 找到。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/04-cancellation-and-limits.zh-CN.md#l4-28)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 限流影响的是执行机会，还是错误传播策略？
2. 让第三个任务和第一个任务都失败。
3. 给所有已接任务保留完成路径。

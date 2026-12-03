# L3-01　并发检查站点

把串行 CheckWebsites 改成并发调用注入的检查函数，返回 URL 到可用状态的映射。

## 本地任务

Check 并发调用 probe，将每个 URL 对应的结果放入 map。输入中的 URL 唯一，空输入返回空 map。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/03-pipelines-and-workers.zh-CN.md#l3-01)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 共享结果表由谁写？
2. 让慢探针等快探针启动。
3. 把并行探测和写入共享结果分开考虑。

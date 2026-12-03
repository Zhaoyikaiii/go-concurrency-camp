# L4-29　按任务上限重试

并发执行带各自重试次数的任务，记录每项的最终错误。等待和重新提交都要响应 context 取消。

## 本地任务

RetryAll 返回与任务顺序一致的最终错误，Retries 是首次失败后还能尝试的次数，最多 n 项在途。取消后停止新尝试。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/04-cancellation-and-limits.zh-CN.md#l4-29)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 首次调用是否计入重试配额？
2. 在一次失败返回前取消 context。
3. 每次领取新尝试前同时检查剩余次数和取消状态。

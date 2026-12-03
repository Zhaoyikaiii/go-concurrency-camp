# L4-15　给 WaitGroup 的等待加超时

包装 Wait，区分任务都完成和等待超时。另说明超时之后已登记任务的生命周期。

## 本地任务

WaitFor 返回 true 表示等待组已结束，false 表示本次等待超时。原任务继续执行并最终释放辅助等待者。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/04-cancellation-and-limits.zh-CN.md#l4-15)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 超时会不会自动帮调用者完成任务？
2. 先超时，再显式 Done。
3. 给等待完成的通知选一个不会因调用方离开而卡住的方式。

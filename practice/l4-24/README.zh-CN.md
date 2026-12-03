# L4-24　允许等待或立即拒绝的缓冲

为同一 FIFO 提供 Put(ctx)、TryPut 和 Get(ctx)。满时前者等待，后者立即拒绝。

## 本地任务

Buffer 的 TryPut 满时立即失败，Put 等待空位或 context 取消，Get 取最老的值或返回取消错误。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/04-cancellation-and-limits.zh-CN.md#l4-24)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 同一个满缓冲，两个写接口分别许诺了什么？
2. 取消一个正在等待的 Put，然后读回原值。
3. 分清未被接纳和已经写入两种状态。

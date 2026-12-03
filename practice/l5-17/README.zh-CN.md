# L5-17　验证“仍在等待”

给 io.Pipe 和 io.Copy 写测试。写方未关闭时复制应持续等待，关闭后结果应完整到达。

## 本地任务

CopyAsync 在后台从 src 复制到 dst，返回携带最终错误的完成通道。源仍开放时必须继续等待。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/05-debugging-and-measurement.zh-CN.md#l5-17)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 已把当前字节写到 dst，是否意味着复制已结束？
2. 在关闭 pipe 写端的前后分别查询完成通知。
3. 源的 EOF 决定复制结束时刻。

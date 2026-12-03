# L4-04　通用的可取消中继

实现 orDone，把任意输入转给调用方。输入端不来数据或输出端一直没人接时都能响应取消。

## 本地任务

Relay(ctx,in) 可在等输入或等输出时被取消，输入自然结束时完整转发。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/04-cancellation-and-limits.zh-CN.md#l4-04)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 中继可能在哪两处等待？
2. 分别让获取数据与交付数据这两步卡住。
3. 两处等待都需要同一个退出信号。

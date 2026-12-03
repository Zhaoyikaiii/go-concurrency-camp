# L1-06　只读、只写与消息中继

拆成生成、中继和接收三个函数，用参数和返回值的 channel 方向表达各自的权限。

## 本地任务

Relay 从只读输入转发到只写输出，保持顺序，输入结束后关闭输出。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/01-goroutines-and-channels.zh-CN.md#l1-06)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 函数对两个参数分别拥有什么权限？
2. 先写一个调用方，把发送端声明成只写类型。
3. 输入耗尽后，由最后一个输出发送者收尾。

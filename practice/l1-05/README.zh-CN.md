# L1-05　关闭之后还能读到什么

先向缓冲 channel 发送一个整数 0，再关闭。依次记录两次接收得到的值与 ok，并说明再次发送会怎样。

## 本地任务

ReadTwo 对同一整数 channel 连续接收两次，返回每次的值与 ok。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/01-goroutines-and-channels.zh-CN.md#l1-05)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 数值为零能说明通道已耗尽吗？
2. 记录刚关闭的缓冲通道前两次接收各自的 ok。
3. 为每次接收分别保留语言返回的第二个值。

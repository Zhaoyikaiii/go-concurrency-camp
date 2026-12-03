# L1-03　从 0 发到 5，然后收尾

生产者依次发送六个数，消费者用 range 接收。再把输入换成空切片。

## 本地任务

SendAll 把传入顺序保留到 out，最后关闭 out，由调用者启动发送 goroutine。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/01-goroutines-and-channels.zh-CN.md#l1-03)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 接收端如何识别空输入已经结束？
2. 分别把空切片和包含一个 0 的切片送入程序。
3. 在发送循环的共同出口关闭通道。

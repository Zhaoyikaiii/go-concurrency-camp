# L1-04　容量刚好是多少

在同一个 goroutine 中先发送 N 个数，再读回。改变缓冲容量，解释哪一次发送必须等待读者。

## 本地任务

Fill 依次写入调用者提供的缓冲通道并在写完后返回。out 仍归调用者所有。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/01-goroutines-and-channels.zh-CN.md#l1-04)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 哪一次写入首次超出当前空位？
2. 在第三次写入时停止读取，然后只读走一个值。
3. 先让缓冲区表达等待条件，另起无限后台任务会改变 Fill 的返回语义。

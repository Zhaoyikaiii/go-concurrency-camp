# L1-13　尝试一次收发

编写 TrySend 和 TryReceive。此刻无法完成就返回状态，并保留值类型的零值作为合法数据。

## 本地任务

TrySend 和 TryReceive 都立即返回。未收到业务值时 TryReceive 返回 (0,false)。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/01-goroutines-and-channels.zh-CN.md#l1-13)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 未就绪和收到了零值如何区分？
2. 填满容量为 1 的通道后再写一次。
3. 在阻塞操作之外保留一条立即返回的路径。

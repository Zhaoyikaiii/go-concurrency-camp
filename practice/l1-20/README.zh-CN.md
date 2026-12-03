# L1-20　停止消息与确认

发送一串消息，最后发 STOP。接收方处理完后回送确认，发起方收到确认才返回。

## 本地任务

StopAfter 依序接收消息并调用 handle，包含 STOP 本身。处理 STOP 返回后关闭 done 并结束，后续消息不用读取。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/01-goroutines-and-channels.zh-CN.md#l1-20)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 收到 STOP 与处理完 STOP 是同一件事吗？
2. 让处理 STOP 的回调先暂停。
3. 把已完成的通知放在最后一次回调之后。

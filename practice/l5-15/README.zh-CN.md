# L5-15　识别被遗弃的发送者

对一组返回值的 goroutine 只读第一个结果，再停止消费，追踪其余发送者会停在哪里。

## 本地任务

FirstResult 并发启动至少一个函数并返回最先取得的值。较慢函数可在调用方离开后完成并退出。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/05-debugging-and-measurement.zh-CN.md#l5-15)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 谁接收落败任务最后交付的值？
2. 在函数已经返回后才释放慢任务。
3. 让迟到发送者拥有可结束的路径。

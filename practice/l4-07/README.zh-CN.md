# L4-07　多生产者收到统一停机信号

多个生产者向同一管道连续写入。协调者广播取消，等所有生产者完成各自的清理，再关闭出口。

## 本地任务

Producers 创建共享输出，启动多个接受 context 的生产函数。只有所有生产者都返回才能关闭输出。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/04-cancellation-and-limits.zh-CN.md#l4-07)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 发出取消信号等于生产者已经完成清理吗？
2. 让一名生产者清理时等待单独的放行信号。
3. 由知道所有生产者都返回的协调者关闭输出。

# L5-11　无缓冲握手保证了哪次写

原题中工作方先修改变量再接收信号，主方完成发送才读变量。按 Go 内存模型画出事件先后。

## 本地任务

Publish 让 worker 先调用 write，主方在确认 worker 已完成写入后调用 read。请用消息传递建立明确的先后关系。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/05-debugging-and-measurement.zh-CN.md#l5-11)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 要证明哪次写入发生在读取之前？
2. 让写者比读者晚一个虚拟秒。
3. 画出从写操作经同步事件到读操作的箭头。

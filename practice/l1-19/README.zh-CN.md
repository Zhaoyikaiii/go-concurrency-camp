# L1-19　过滤后还有多少条消息

最多启动 100 个生产者，每个生成一个整数，只有奇数才发送。接收端需要自己判断何时结束。

## 本地任务

Odds 并发检查每个候选数，只输出奇数，关闭后可以 range 到尽头。顺序不作要求。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/01-goroutines-and-channels.zh-CN.md#l1-19)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 接收者怎样知道最后一个不产生消息的任务也结束了？
2. 测试一组全部为偶数的输入。
3. 等待处理者的数量和期望接收的消息数可以不同。

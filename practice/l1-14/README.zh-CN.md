# L1-14　推演 nil channel 的 select

打开原题，先遮住答案。逐轮写下缓冲区里有什么、哪条分支就绪，以及变量被设为 nil 后发生什么。

## 本地任务

实现 SelectTrace。用容量为 1 的空通道循环 select，成功发送记 3，成功接收记 2 并将通道设为 nil，default 记 1 后返回轨迹。把循环写在本地函数中以验证预测。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/01-goroutines-and-channels.zh-CN.md#l1-14)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 第一轮有哪些分支能立即进行？
2. 画出容量为一的缓冲区在每轮开始时的占用情况。
3. 把 nil 通道和已经关闭的通道分别推演。

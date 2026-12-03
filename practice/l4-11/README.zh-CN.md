# L4-11　分片查找，命中就停

把一个无序整数切片划分给多个 goroutine，同时监听总超时和命中信号。

## 本地任务

Find 分片查找 target，n>=1。命中返回 true，正常查完返回 false，已取消的 context 返回其错误。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/04-cancellation-and-limits.zh-CN.md#l4-11)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 哪个事件能让所有查找者一起退出？
2. 把命中值放在末片，再试一次调用前已取消。
3. 分别表示找到、查完、外部取消三种结局。

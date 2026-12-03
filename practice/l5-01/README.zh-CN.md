# L5-01　循环变量属于哪一次迭代

先预测中文题中 goroutine 读取循环变量的结果，再给 main 增加明确等待。比较循环内用 := 声明与给外部变量赋值的写法。

## 本地任务

Capture 在循环中启动 n 个 goroutine，各记录自己那次迭代的索引。版本实验时比较循环内声明和循环外复用的变量。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/05-debugging-and-measurement.zh-CN.md#l5-01)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 捕获的是每轮新变量，还是循环外同一个变量？
2. 让所有 goroutine 等同一个信号，循环结束后再一起读取索引。
3. 把 goroutine 真正需要的那次取值明确传入。

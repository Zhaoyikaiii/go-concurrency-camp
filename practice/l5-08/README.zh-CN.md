# L5-08　切片并发 append 丢了什么

给多个 goroutine 共同追加的切片定位竞态，检查底层数组和切片头分别由谁修改。

## 本地任务

AppendAll 并发收集编号 0 到 n-1。每个编号出现一次，顺序不限。用 -race 验证访问切片的方式。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/05-debugging-and-measurement.zh-CN.md#l5-08)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 多个 append 共同修改了切片的哪些字段？
2. 先校验编号集合，再比较仅判断长度会遗漏什么。
3. 让每次写入有独占的位置，或保护整个 append。

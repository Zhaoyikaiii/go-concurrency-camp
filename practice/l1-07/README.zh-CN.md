# L1-07　让生成器交付自己的输出

设计返回只读 channel 的函数。调用方随时可以开始 range，生产者负责结束消息流。

## 本地任务

Generate 接受任意个整数，立即交付只读输出，后台按原顺序产生所有值。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/01-goroutines-and-channels.zh-CN.md#l1-07)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 生成器可否在读者尚未取得返回值时阻塞？
2. 试着首先调用 Generate()，直接对返回值 range。
3. 将输出的全部发送和关闭交给同一个拥有者。

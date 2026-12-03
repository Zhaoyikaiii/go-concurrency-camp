# L5-18　不同大小的缓冲区共用 sync.Pool

检查偶发的大请求和频繁的小请求共同复用 bytes.Buffer 会怎样。为大对象设置单独的归还策略。

## 本地任务

实现 BufferPool。Put 拒绝容量超过 max 的缓冲，返回值表示是否接纳。Get 始终交付长度 0 的可用缓冲。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/05-debugging-and-measurement.zh-CN.md#l5-18)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 复用的是长度还是底层容量？
2. 向同一池交替归还很大和很小的缓冲。
3. 把接纳策略和复用后的清理分别验证。

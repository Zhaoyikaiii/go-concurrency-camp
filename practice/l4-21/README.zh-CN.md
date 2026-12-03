# L4-21　带突发容量的令牌桶

为调用方实现 Wait，桶初始填满，按固定间隔补充令牌，达到容量后停止积累。

## 本地任务

Bucket 初始装满 burst 个令牌，每 interval 补一个，最多达到 burst。Wait 可取消，Close 结束后台资源。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/04-cancellation-and-limits.zh-CN.md#l4-21)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 空闲时间能把令牌积到多高？
2. 耗尽初始令牌，在下次补充前撤销一个等待者。
3. 将容量、补充节拍和等待者的生命周期逐一标出。

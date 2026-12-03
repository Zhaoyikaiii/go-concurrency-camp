# L4-03　取消一个被阻塞的生成器

让生成器返回消息流，调用方拿到所需数据后取消。然后把生成与平方两级都改成感知 context。

## 本地任务

Generate 和 Square 是可取消的两级流水线，每级拥有自己的输出，即使读者停止读取也需关闭退出。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/04-cancellation-and-limits.zh-CN.md#l4-03)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 卡在发送上时能否走到循环顶部检查取消？
2. 启动两个阶段后先不给它们读者。
3. 在实际会阻塞的边界监听 Done。

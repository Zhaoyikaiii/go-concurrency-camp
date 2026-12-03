# L3-25　流经过时旁路记录

写一个对外保持原元素类型的 Print 阶段，逐项记录并转发。再写只消费到结束的 Drain 作为终点。

## 本地任务

Tap 记录每个经过的值再向下游转发并关闭输出。Drain 忽略内容直到自然结束或 context 取消。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/03-pipelines-and-workers.zh-CN.md#l3-25)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 输入结束与输入暂时没值如何区分？
2. 先跑一个空流，再让一个永不关闭的流被取消。
3. 终点也需要检查接收的 ok 状态。

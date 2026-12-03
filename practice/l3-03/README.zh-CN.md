# L3-03　让生产和消费重叠

把串行的模拟消息获取与处理拆成两个阶段，使消费者在生产者获取下一条消息时就能开始工作。

## 本地任务

Process 将 get(i) 的结果交给 consume。一个生产者顺序获取 n 项，一个消费者按序处理，两个阶段可以重叠。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/03-pipelines-and-workers.zh-CN.md#l3-03)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 必须等所有项取齐才能处理第一项吗？
2. 让第二次获取等第一次消费。
3. 通道关闭负责通知消费阶段已无后续输入。

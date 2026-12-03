# L3-08　把 n 个变换级串起来

编写 inc，使每一级读取输入流并对每个值加一。由调用方决定串几级。

## 本地任务

Chain 将同一输入串过 n 个异步加一级，n=0 时为原流，最终输出关闭。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/03-pipelines-and-workers.zh-CN.md#l3-08)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 下一层应该读取哪个通道？
2. 从零级到一级到两级，观察每一层的首值。
3. 构建新阶段后把它的输出当作后续输入。

# L4-05　多个结束信号合成一个

接受若干 channel，只要其中一个可读或关闭，就关闭聚合输出。明确空列表和单输入的行为。

## 本地任务

Any 在任一输入可读或关闭时关闭输出。无输入时返回 nil，以便在 select 中禁用这个分支。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/04-cancellation-and-limits.zh-CN.md#l4-05)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 胜者出现后，监听其他输入的协程怎样退出？
2. 只关闭最后一路，其余输入永远沉默。
3. 用共同结束信号，或让一处等待覆盖全部输入。

# L4-02　整场限时的命令行测验

读取题目并依次接收答案。用户确认开始后才给整场测验计时，时间用尽就报告已答对的题数。

## 本地任务

Quiz 在整场时限内依次将收到的答案与 expected 比对，返回得分。答完、输入结束或时间用尽即可返回。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/04-cancellation-and-limits.zh-CN.md#l4-02)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 等待下一份答案时，谁还能观察到整场到期？
2. 只交第一份正确答案，之后永远不发。
3. 让输入和计时共同决定是否继续。

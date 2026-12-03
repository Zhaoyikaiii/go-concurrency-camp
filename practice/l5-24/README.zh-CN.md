# L5-24　排查共享倒计时

读者显示剩余秒数，后台 goroutine 对同一变量递减。找出读写之间缺失的同步。

## 本地任务

Countdown 将初值和每个节拍递减后的剩余值依次发出，到 0 关闭。提前关闭 ticks 时结束。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/05-debugging-and-measurement.zh-CN.md#l5-24)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 读者与递减者是否需要共享一个可变整数？
2. 手动发两个节拍，观察每次的值。
3. 明确倒计时状态的唯一拥有者。

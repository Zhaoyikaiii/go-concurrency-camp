# L1-11　交替输出 Foo 和 Bar

给两个 goroutine 分配不同的打印回调，各自执行 n 次。再做中文变体，将每轮改为两个数字与两个字母。

## 本地任务

Alternate 启动两种打印角色，严格轮流调用 foo 和 bar，各 n 次。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/01-goroutines-and-channels.zh-CN.md#l1-11)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 开局由谁持有第一次打印的资格？
2. 只跑一轮，检查最后一次交接是否还需要接收者。
3. 普通轮次和最终退出需要不同的收尾条件。

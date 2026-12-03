# L2-21　零、奇数与偶数轮流打印

让三个 goroutine 各负责零、奇数、偶数，只通过各自的回调输出。每个正整数前都要有一个零。

## 本地任务

ZeroOddEven 协调三种角色。为零、奇数与偶数分别执行各自的 emit(role,value)，role 为 zero、odd、even。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/02-shared-state.zh-CN.md#l2-21)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 打印零以后，下一次允许哪个角色输出？
2. 分别画出上界为奇数和偶数时的最后一轮。
3. 让一份令牌代表下一次回调的权限。

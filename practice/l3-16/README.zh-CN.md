# L3-16　四种角色输出 FizzBuzz

为普通数字、3 的倍数、5 的倍数和二者公倍数各建一个 goroutine，共同产生顺序输出。

## 本地任务

FizzBuzz 让四种角色分别处理相应整数，通过 emit 依次产生字符串。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/03-pipelines-and-workers.zh-CN.md#l3-16)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 同时满足两个整除条件时该谁处理？
2. 从 14 推到 16 观察每个角色获得的权限。
3. 每个整数只交给一个角色并等待输出后推进。

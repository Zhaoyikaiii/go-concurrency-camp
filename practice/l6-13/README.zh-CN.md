# L6-13　空锅只叫一次厨师

多名用餐者轮流从锅里取一份，锅空时请求厨师一次补足 M 份。

## 本地任务

Pot 初始为空，每次 refill 补满 M 份。Take 消耗一份，多人同时发现空锅时只能有一人调用 refill。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/06-synchronization-puzzles.zh-CN.md#l6-13)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 谁把“看见空锅”变成“一份补锅请求”？
2. 让 17 个人共享容量为 4 的锅。
3. 将补锅中与可消费两个状态区分。

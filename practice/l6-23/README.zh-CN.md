# L6-23　托育中心的动态配额

成人和儿童各自可以进入或离开，始终保持儿童人数不超过成人数的三倍。

## 本地任务

Center 提供成人入场、尝试离场以及儿童尝试入场、离场。修改人数前同时满足儿童数不超过成人三倍。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/06-synchronization-puzzles.zh-CN.md#l6-23)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 成人离开与儿童进入影响的是哪一个共同不变量？
2. 让两位成人负责六名儿童，再同时尝试放人。
3. 检查和改变配额须落在同一操作里。

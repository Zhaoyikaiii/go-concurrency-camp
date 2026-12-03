# L3-17　多时区时钟墙

GoPL 8.1 要求让 clockwall 同时读取多个时钟服务器，把每个地区的时间更新到自己的显示位置。

## 本地任务

Wall 并发读取各时区输入并输出带 Zone 与 Time 的 Tick，单一时区停顿时其他时区仍可更新，全部关闭后退出。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/03-pipelines-and-workers.zh-CN.md#l3-17)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 一个时区不出读数，谁还应该可以前进？
2. 只让一个数据源更新两次。
3. 在合并前给每条读数附上来源。

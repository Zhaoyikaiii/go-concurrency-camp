# L7-07　按根目录持续报告磁盘用量

GoPL 8.9 要求同时遍历多个起始目录，定期显示每个根目录各自的汇总值。

## 本地任务

Usage 为每个不同根名并发调用 scan。scan 可以多次 emit 文件字节数，Usage 每次向输出发送该根当前累计的字节数。各根独立推进，扫描结束后关闭输出。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/07-projects-and-labs.zh-CN.md#l7-07)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 让根目录之间独立启动。
2. 增量属于哪一个根，累计值就应归哪一个根管理。
3. 最后一个扫描任务退出后再一次性关闭输出。

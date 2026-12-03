# L4-20　限制爬虫启动频率

按 loong 原题限制抓取启动频率，每秒最多启动一次。允许先前的慢请求仍在执行。

## 本地任务

Pace 每隔 interval 至多启动一项 fetch，首项可以立即启动。慢任务不会推迟下一项的启动，返回前等所有任务结束。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/04-cancellation-and-limits.zh-CN.md#l4-20)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 限制的是启动次数，还是同时运行的数量？
2. 让每次抓取耗时等于两个启动间隔。
3. 把启动节拍与等待任务结束分开。

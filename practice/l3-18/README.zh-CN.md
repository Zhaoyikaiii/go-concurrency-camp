# L3-18　抓取带环的链接图

将 Tour 提供的假 Fetcher 改为并发遍历，每个 URL 最多抓取一次。再按 GoPL 8.6 的要求实现以起点为 0 的最大跳数。

## 本地任务

Crawl 在注入的邻接表查询上并发遍历，起点深度为 0。返回在 maxDepth 内访问的节点，每个节点最多 fetch 一次。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/03-pipelines-and-workers.zh-CN.md#l3-18)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 同一节点通过较长路径先到达，会不会耗尽它的剩余深度？
2. 画出长短两条路都到达 x、x 后还有 y 的图。
3. 按层推进，或把发现节点与扩展剩余深度分开记录。

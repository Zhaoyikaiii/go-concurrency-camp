# L7-14　修复并发 LRU 缓存

保护缓存索引、淘汰顺序以及请求慢数据库的路径，让并发命中和淘汰都能正确更新状态。

## 本地任务

实现并发安全、固定正容量的 LRU。Put 插入或更新，Get 命中即提升为最近使用。超容量时只淘汰最久未使用项。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/07-projects-and-labs.zh-CN.md#l7-14)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 画出每次访问后的最近使用顺序。
2. 一次 Get 命中也会写入顺序信息。
3. 索引和淘汰顺序需要作为同一个状态更新。

# L5-14　配置快照的原子替换

发布包含一组互相依赖字段的新配置，让读者每次取得一个完整版本。

## 本地任务

Store 用整份 Snapshot 发布两个字段。Load 取得同一版本的副本，零值初始字段均为 0。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/05-debugging-and-measurement.zh-CN.md#l5-14)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 读者分别读取两个字段会跨越一次发布吗？
2. 不断交替发布和为零的两组值。
3. 把读者需要的字段放进同一个不可变版本。

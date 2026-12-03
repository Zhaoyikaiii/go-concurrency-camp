# L2-10　首次使用才构建查找表

GoPL 9.2 要求延迟初始化 PopCount 查找表。再用 OnceValue 缓存一份平方根表，对照调用者拿到的结果。

## 本地任务

NewLookup 返回延迟初始化的查表函数。第一次查询才调用 build，同一实例只构建一次；缺少的键返回 0。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/02-shared-state.zh-CN.md#l2-10)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 初始化函数何时得到第一次调用？
2. 创建查询函数后先不查询，统计构建次数。
3. 一次性状态需要被所有查询共享。

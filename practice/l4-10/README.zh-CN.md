# L4-10　在调用链内传递请求标识

用 context 传入请求 ID，让下游读取，约定缺少标识时的默认行为。

## 本地任务

WithID 派生请求上下文，ID 读取标识，缺失时返回空串。使用独立的键类型以免冲突。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/04-cancellation-and-limits.zh-CN.md#l4-10)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 不同请求会不会读取同一个全局字符串？
2. 同时派生两个子上下文，再查询根上下文。
3. 把键的作用域和请求的作用域分别限定。

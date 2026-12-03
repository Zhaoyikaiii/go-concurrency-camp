# L4-09　把取消传到请求的最深处

编写调用慢存储的 HTTP handler，将请求的 context 交给存储。使存储能主动放弃工作。

## 本地任务

Handler 把请求 context 交给 store。成功时写正文，存储返回错误且请求已取消时结束并保持正文为空。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/04-cancellation-and-limits.zh-CN.md#l4-09)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 存储收到的是请求上下文还是全新的上下文？
2. 让假存储在 Done 上等候，再取消请求。
3. 从 HTTP 边界一路把同一个取消关系传下去。

# L2-11　记住初始化失败

实现 Lazy.Get，让首次载入产生的值与错误一起被后续调用复用。

## 本地任务

Lazy 接受可能失败的加载函数，返回可并发调用的 Get 闭包，首次产生的值与错误都记住。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/02-shared-state.zh-CN.md#l2-11)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 错误也属于初始化的结果吗？
2. 把加载器替换成每次都会失败的函数。
3. 保证所有调用者在首次加载返回之后读取同一组结果。

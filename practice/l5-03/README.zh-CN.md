# L5-03　在调用链里重复加锁

沿 A→B→C 的调用链标注持有的 Mutex，找出 C 开始前谁有能力解锁。

## 本地任务

Chain 有一条 A→B→C 的调用链。Run 保护整次更新，使每次调用的三个事件相邻且不会递归获取同一把锁。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/05-debugging-and-measurement.zh-CN.md#l5-03)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 谁是这把锁的拥有者，内层函数是否已在保护之下？
2. 画出 A、B、C 的调用关系，在边上标出锁状态。
3. 让对外入口和已持锁的内部方法有清晰边界。

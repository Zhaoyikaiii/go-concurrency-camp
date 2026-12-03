# L5-10　两个工人领到同一编号

从 1 开始，多个 goroutine 寻找数组中下一个空槽并填入连续编号。把“查找空槽并占有它”作为整体检查。

## 本地任务

Allocator 的零值从 1 开始分配整数编号，每次 Next 都须唯一且连续。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/05-debugging-and-measurement.zh-CN.md#l5-10)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 找下一个可用编号与占用它是否是一件原子操作？
2. 同时释放一百个领取者再核对编号。
3. 给“领取成功”找一个所有调用者都认同的瞬间。

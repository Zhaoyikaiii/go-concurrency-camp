# L3-23　只保留最近 N 项的环形缓冲

实现 write、read 和 close。空间用完时新写入覆盖最老的未读值，关闭后允许读完积压。

## 本地任务

Ring 容量为 n>=1，Write 满时覆盖最老项；Close 后依然可以 Read 积压，耗尽后返回 false，空且未关闭时等待。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/03-pipelines-and-workers.zh-CN.md#l3-23)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 覆盖时写指针和最老记录的位置怎样变化？
2. 容量 1 时先读再写，然后连续写两次。
3. 关闭状态和缓冲区是否仍有数据是两个独立条件。

# L6-19　搜索、插入与删除并存

在链表上允许多名搜索者、一名插入者与搜索者共存。删除者必须独占。

## 本地任务

ListGate.Do 根据 search、insert、delete 协调回调。搜索可与单个插入者同时进行，删除独占，插入者之间互斥。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/06-synchronization-puzzles.zh-CN.md#l6-19)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 搜索和插入的兼容性可以直接用一把普通读写锁表达吗？
2. 让搜索回调负责放行正在进行的插入。
3. 先列出角色两两兼容表，再设计同步协议。

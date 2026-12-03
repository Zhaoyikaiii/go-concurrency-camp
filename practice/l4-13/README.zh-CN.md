# L4-13　每类搜索取最快副本

搜索分成若干类别，每类有可互相替代的副本。先在类内竞速，再收集各类结果。

## 本地任务

Search 从每一组非空副本中取最快值，返回切片按类别顺序排列，父 context 取消时返回其错误。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/04-cancellation-and-limits.zh-CN.md#l4-13)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 取消某类的落后副本，会不会意外取消下一类？
2. 让两个类别以相反顺序完成。
3. 区分类内竞速与类间汇总的两层生命周期。

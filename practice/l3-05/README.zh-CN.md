# L3-05　按名称查找并稳定输出路径

并行遍历目录，匹配文件名，等所有子目录完成后排序输出。

## 本地任务

FindName 在 fs.FS 中递归查找文件名含 fragment 的普通文件，返回按路径排序的结果。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/03-pipelines-and-workers.zh-CN.md#l3-05)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 文件名和文件内容哪一个参与匹配？
2. 交换两个目录的创建顺序。
3. 所有结果收齐后再决定对外顺序。

# L3-20　将同一条流复制两份

实现 tee，使每个输入分别出现在两个输出中。支持读者速度不同以及 context 取消。

## 本地任务

Tee 输出两个只读流。正常运行时两路都收到每项，等待任一读写时，取消必须能让两路关闭。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/03-pipelines-and-workers.zh-CN.md#l3-20)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 同一项已经交付给哪一路？
2. 只启动一个读者，然后取消。
3. 在向第二个读者等待时也要保留退出路径。

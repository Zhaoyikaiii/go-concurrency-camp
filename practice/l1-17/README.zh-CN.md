# L1-17　等价二叉树

为二叉搜索树编写 Walk，将中序遍历结果逐个发送。再编写 Same，比对两棵树的值序列。

## 本地任务

Walk 将二叉树的中序值写入 out 并关闭。Same 判断值序列相等，即使提前发现差异，后台遍历也应退出。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/01-goroutines-and-channels.zh-CN.md#l1-17)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 比较者先发现差异时谁还可能在发送？
2. 用一棵深树与一个首值不同的单节点比较。
3. 选定排空或通知退出的协议，并用同一个协议结束两方。

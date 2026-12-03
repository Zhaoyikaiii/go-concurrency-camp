# L2-03　只增不减的最大值

实现 UpdateMax。多个写者向同一对象提交候选值，读者随时能读取目前的最大值。

## 本地任务

实现零值为 0 的 Max，Update 只接受更大的值，Load 可随时读取。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/02-shared-state.zh-CN.md#l2-03)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 看到旧值后，写回时旧值还一定是它吗？
2. 让很多小值与一个大值竞争。
3. 如果用 CAS，观察比较失败后应从哪个值重新开始。

# L5-27　让并发 map 的测试覆盖交错

编写可重复运行的压力测试，安排同键争用、不同键并行和读写交错，保留可核对的最终账本。

## 本地任务

Counts 并发汇总整数键出现的次数，每项由一个调用者处理，返回完整账本。用 -race 和 -count 检查。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/05-debugging-and-measurement.zh-CN.md#l5-27)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 这个断言是在验证总条数，还是每个键都没有丢更新？
2. 增加同键竞争，同时保留一些互不相同的键。
3. 用可确定的最终账本验证并发写入。

# L3-07　整数流水线

串接生成、变换和归约三个阶段，先做平方求和，再换成筛选加映射。

## 本地任务

SquareSum 建立筛选、平方、求和流水线。evenOnly 决定是否只保留偶数。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/03-pipelines-and-workers.zh-CN.md#l3-07)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 空输入时谁会先关闭输出？
2. 把过滤器设成拒绝全部元素。
3. 逐段标明输入端、输出端以及关闭责任。

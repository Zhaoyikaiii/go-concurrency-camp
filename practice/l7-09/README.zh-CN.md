# L7-09　目录的单一稳定指纹

并行计算各文件摘要，再以确定的文件顺序合成目录的一个摘要值。

## 本地任务

Fingerprint 并发取得文件的内容，以路径字典序拼接每个文件的原始 16 字节 MD5，再对拼接结果计算一次 MD5。空输入定义为 MD5(nil)。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/07-projects-and-labs.zh-CN.md#l7-09)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 先写出串行聚合顺序。
2. 读取完成的顺序可能和路径顺序不同，为每个结果保留路径或位置。
3. 传给最终哈希的是二进制摘要，注意和十六进制字符串区分。

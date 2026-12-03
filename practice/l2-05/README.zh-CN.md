# L2-05　读多写少的缓存

给键值缓存实现并发 Get 和 Set，划定读锁、写锁各自保护的范围。

## 本地任务

Cache 的零值可用，Set 替换字符串，Get 返回值和存在标志。为大量并发读者实现共享读锁。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/02-shared-state.zh-CN.md#l2-05)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 读者之间会修改同一份数据吗？
2. 并行访问已有键和新键，运行竞态检测。
3. 把首次构建 map 也放入写操作的同步范围内。

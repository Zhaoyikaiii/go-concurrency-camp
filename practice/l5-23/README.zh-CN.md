# L5-23　多把锁的获取次序

多个更新请求要同时修改一组玩家分数。相同玩家可能出现在不同请求中，且请求给出的次序不同。

## 本地任务

Scores.Apply 把同一组互不重复玩家的分数同时加一，Snapshot 返回独立切片；并发请求可给出相反的锁定顺序。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/05-debugging-and-measurement.zh-CN.md#l5-23)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 两项请求按相反顺序获取相同锁时会停在哪里？
2. 画出 A 持第一把锁、B 持第二把锁的等待关系。
3. 选择统一加锁次序或单一事务边界。

# L4-18　限制同时在途的任务

用可取消的信号量为下游调用设置并发上限 K，每个拿到许可的任务结束时归还许可。

## 本地任务

Semaphore 原子获取一个名额，等待中取消应返回 ctx.Err()。Release 归还已持有的名额。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/04-cancellation-and-limits.zh-CN.md#l4-18)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 等待者取消后是否占用过名额？
2. 占满两份许可再取消第三人。
3. 把成功获取与归还配对，取消路径单独处理。

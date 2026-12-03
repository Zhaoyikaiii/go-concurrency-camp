# L7-17　过载的 HTTP 工作队列

限制接入队列容量，用固定数量的 worker 处理连接，队列满时返回服务忙。

## 本地任务

NewQueue 创建固定 worker 数和有限等待名额。TrySubmit 立即返回是否接纳；拒绝的任务从未执行。Stop 排空并关闭队列。可据此把拒绝映射到 HTTP 503。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/07-projects-and-labs.zh-CN.md#l7-17)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 分别数正在运行和正在排队的任务。
2. 为入队动作写出不能立即完成时的分支。
3. 设计停机与提交的同步顺序，防止发送到已关闭的队列。

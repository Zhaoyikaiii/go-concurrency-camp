# L7-19　处理第一次和第二次中断

在有后台进程的程序里处理 SIGINT，第一次通知它自行停止，第二次在它仍未退出时立即结束。

## 本地任务

Interrupts 监听可注入的信号。第一次调用 startDrain（它应立即返回），随后优先等待 drained 或第二次中断。正常排空返回 false；第二次中断调用 force 并返回 true。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/07-projects-and-labs.zh-CN.md#l7-19)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 把第一次信号前后的状态分开。
2. 发起排空后仍须继续读信号。
3. 用两个回调记录行为，测试里就可以观察强制退出。

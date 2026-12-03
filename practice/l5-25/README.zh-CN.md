# L5-25　用阻塞采样定位慢消费者

从官方诊断文档改编。让多个生产者向慢消费者发消息，采集 block profile 并定位累计等待最多的调用点。

## 本地任务

Capture 开启阻塞采样，执行 work，再向 w 输出可读的 block profile（debug=1），结束时关闭本次采样。本题独立进程运行。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/05-debugging-and-measurement.zh-CN.md#l5-25)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 采样在哪一段运行期间才有效？
2. 先用一个必须等待对端的收发动作产生样本。
3. 用 runtime/pprof 导出 block 配置的结果，并恢复采样设置。

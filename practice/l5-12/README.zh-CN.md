# L5-12　双重检查能否发布完整对象

检查自制 Once 的标志、互斥锁与初始化函数的顺序。分别分析对标志的数据竞争和提前返回。

## 本地任务

Once.Do 让首个 f 完整返回后才允许其他调用返回，且同一实例只运行一次 f。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/05-debugging-and-measurement.zh-CN.md#l5-12)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. “已经开始”能代表“初始化完成”吗？
2. 卡住初始化的中间一步，再让第二个读者启动。
3. 发布结束标志前先让初始化效果对读者可见。

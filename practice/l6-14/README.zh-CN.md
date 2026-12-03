# L6-14　会睡觉的理发师

为一位理发师、有限等候位及陆续到达的顾客建模，满员时允许离开。再要求按入队先后服务。

## 本地任务

实现理发店的等候室。Enter(id) 在满时立即拒绝，Next 等待并按入队顺序取客，关闭后排尽等待者。容量仅统计等候位。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/06-synchronization-puzzles.zh-CN.md#l6-14)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 正在理发和还在等待的人是否占用同一份容量？
2. 先让空店理发师调用 Next，再令首位顾客入店。
3. 给等候室定义一个清晰的入队与出队点。

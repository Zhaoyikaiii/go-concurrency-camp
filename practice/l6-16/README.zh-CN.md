# L6-16　驯鹿和精灵同时找圣诞老人

九头驯鹿就绪或三名精灵成组时唤醒协调者，两种条件同时满足时按原题优先级处理。

## 本地任务

本地先实现协调者的并发安全调度。Arrive 登记 deer 或 elf；Next 从已就绪请求选下一组并扣除，驯鹿九只成组，精灵三人成组，同时满足优先驯鹿，无组返回空串。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/06-synchronization-puzzles.zh-CN.md#l6-16)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 两个条件在同一个判断点满足时，谁先被处理？
2. 先攒够六名精灵和九只驯鹿，再连续调度。
3. 一次选择与扣减对应整组等待者。

# L6-24　巡查中的房间

协调学生与管理员。管理员可在空房或超过 50 名学生时进入，在房内时阻止新学生，并在学生离开后再离开。

## 本地任务

Party 的 TryStudent、TryDean、DeanOut 是非阻塞状态转换。管理员只可在无人或超过 50 人时进入，在屋内时阻止学生进入，学生清空后才可离开。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/06-synchronization-puzzles.zh-CN.md#l6-24)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 50 和 51 哪个触发清场？
2. 逐一尝试管理员在场时学生的入场与离场。
3. 让管理员状态参与每个相关的准入判断。

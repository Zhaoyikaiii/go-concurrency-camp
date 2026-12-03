# L4-16　组队大厅的开局与超时

玩家达到人数门槛就一起开局，未到齐时可由超时事件让所有等待者离开。

## 本地任务

Lobby 等 n 人开局，所有早到和晚到的 Join 调用共享同一结局。创建时的期限先到则返回 false，开局成功返回 true。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/04-cancellation-and-limits.zh-CN.md#l4-16)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 同一场游戏能否同时被判成开局和取消？
2. 在人数只差一人的时候让时钟先走完。
3. 把最终决定记录一次并广播给全组。

# L6-26　按阶段颁证

给申请者、旁听者和法官建模。法官在场时限制入场，已入场者登记完毕才能确认，确认后才可领证。

## 本地任务

本地先做颁证协议的并发安全状态机。申请者 Enter、CheckIn，法官 JudgeIn、Confirm、JudgeOut，申请者 Leave。无效转换返回 false。只对全体已登记的本轮成员确认。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/06-synchronization-puzzles.zh-CN.md#l6-26)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 确认时除了已入场人数还要知道哪个计数？
2. 让最后一人在法官进入后才登记。
3. 把权限与当前轮次绑定，避免下一轮继承上一轮的确认。

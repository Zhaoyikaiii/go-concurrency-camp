# L7-13　并发会话的过期清理

请求处理程序更新最后活动时间，后台定期清除失活会话。使用原题中的活动与清理期限。

## 本地任务

Sessions.Touch 记录活跃会话，Sweep 删除距最近更新至少 ttl 的会话并返回删除数。Has 查询当前成员。续期、扫描和查询允许并发调用。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/07-projects-and-labs.zh-CN.md#l7-13)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 保存最近活动的时间，再由扫描统一清理。
2. 扫描中读到过期状态后，会话可能已经续期。
3. 把验证和删除置于一致的状态视图内。

# L7-03　聊天室的成员与昵称

给聊天服务器加入成员名册和登录昵称。处理用户进入、发言、离开与重复查询。

## 本地任务

零值 Chat 可用。Join 注册唯一昵称并返回加入后的有序名册，Say 把在线成员的发言格式化为“昵称: 消息”，Leave 注销成员，Roster 返回有序快照。

## 练习文件

[English](README.md)

[编辑实现](exercise.go) · [阅读测试](exercise_test.go) · [原题与扩展验收](../../exercises/07-projects-and-labs.zh-CN.md#l7-03)

在本目录执行 `go test -count=1 .`，绿灯后执行 `go test -race -count=3 .`。

## 分步提示

1. 区分成员身份和一次发言。
2. 构建名册时取同一时刻的快照，再按昵称排序。
3. 检查重名判断和登记是否放在一个不可分割的操作内。

# 题包与评测接口

[English](exercise-format.md) · 简体中文

## 新增一道 Go 题

内置题包使用 `go/v1`。每题一个目录，例如 `practice/l8-01/`，题号为 `L8-01`，等级为 8。同一个题号在整个题库中必须唯一。把题目添加到相应的 `exercises/*.md` 章节，英文和中文章节分别使用 `### L8-01 Title` 和 `### L8-01　标题`，并链接到同语言的本地题面。

| 文件 | 用途 |
| --- | --- |
| `README.md` | 英文题面以 `# L8-01 Title` 开头，写明目标，在 `## Local task` 下写验收要求，在 `## Hints` 下写三个编号提示。参见[英文题面](../practice/l1-01/README.md)。 |
| `README.zh-CN.md` | 第一行使用 `# L8-01　标题`，题号与标题之间用全角空格。接着写目标，在 `## 本地任务` 下写验收要求，在 `## 分步提示` 下写三个编号提示。可参考 [L1-01 题面](../practice/l1-01/README.zh-CN.md)。 |
| `exercise.go` | 答案初始模板，提供题目接口。训练营首次打开该题时将其复制为工作答案。 |
| `exercise_test.go` | 必需的验收测试，应当有能在正确实现上通过的 Go 测试。 |
| 其他 `*_test.go` | 可选的额外测试或基准，逐个登记。 |

评测把工作答案、当前题已登记的材料、`practice/go.mod` 和已登记的 `practice/internal/check/` 公共辅助代码复制到临时目录，再运行 `go test`。启用竞态检测时额外传入 `-race`。评测记录关联实际送测的源码字节，测试可以读取本机用户有权访问的资源。

## 登记题库材料

提交并审阅题面和测试后，运行以下命令。将 `<commit>` 替换为审阅过的提交。路径相对于 `practice/`。

```shell
python tools/update_grading.py --commit <commit> l8-01/README.md l8-01/README.zh-CN.md l8-01/exercise_test.go
go test ./internal/camp -run 'TestCatalogMatchesAllIndexedExercises|TestShippedGradingManifest'
```

改动公共辅助代码或增加基准测试时，同样显式列出每个文件。脚本从指定的 Git 提交读取内容，生成按 LF 计算的 SHA-256。审阅并提交 `internal/camp/grading.sha256`，重新构建后生效。运行训练营和恢复历史均可离线进行。

## 添加其他题型

应用在入口用 `camp.NewRegistry` 注册所支持的 `camp.ExerciseProvider` 实例，内置实现由 `camp.GoExercises()` 提供。每个 provider 负责以下四件事。

1. `Format` 声明带版本的类型标识、题面、可编辑答案、主测试文件名，以及是否支持竞态检测。三个文件名必须是互不相同的单个本地文件名。
2. `MatchesRoot` 识别题包。`Discover(root, language)` 根据指定语言返回题号、等级、题名、目标、验收要求、提示和题目目录。题号可包含英文字母、数字、横线和下划线。注册表统一转为大写。
3. `VerifyReference` 验证并读取题面和测试资料，供导师和只读查看器使用。
4. `Prepare` 接收此次提交的答案字节，校验并固定全部评测输入，返回 `Assessment`。`Digest` 随答案或评测规则变化。`Run` 执行这一份输入，返回状态、逐项结果和输出，并响应上下文取消。

`Run`、`ReadResult`、SQLite 版本记录和恢复共用同一份题目定义。扩展题型时可以参考 `internal/camp/provider_test.go`，其中的纯文本评测覆盖了发现、保存成绩、识别过期成绩和恢复版本。

## 维护训练工具

| 代码位置 | 职责 |
| --- | --- |
| `internal/tui`、`internal/cli` | 终端界面、按键和命令行入口。 |
| `internal/ide` | 打开文件和定位行列、在支持的 Agent 中打开提问草稿。 |
| `internal/camp` | 定义题型和验收接口，管理答题工作文件和恢复操作。`main.go` 负责注册启用的题型。 |
| `internal/history`、`internal/ent/schema` | 读写 SQLite 中的答案版本、验题结果和日志，以及对应的 Ent 模型。 |
| `internal/tutor` | 组装经校验的学习材料，调用配置的 AI 服务。 |

在仓库根目录运行 `make test` 可测试主模块，`make check` 还会执行 `go vet ./...`。修改题目后可用 `make check-catalog` 单独核对索引和评测清单。

修改 Ent schema 后运行 `make generate`。该目标使用 Go 1.25.11 执行 `go generate ./internal/ent`，与仓库中的 Ent v0.14.5 生成代码一致。首次使用时，Go 可能需要下载该工具链。

## 界面文案

中英文界面文案集中在 `internal/i18n/messages.go` 的 `messages` 中。使用按功能分组的点分键，例如 `history.kind.restore`。业务代码调用 `i18n.Text("history.kind.restore")`。有插值的文案须保留对应的 Go 格式化参数。

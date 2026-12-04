# Go 并发练习题库

[English](README.md) · 简体中文

181 道中英双语练习，分为 7 个层级，从 goroutine 和 channel 到工作池、竞态检测和分布式实验。每题都有可编辑的 Go 模板、验收测试和三级提示。

## 开始练习

安装 Go 1.25 或更高版本，在仓库根目录运行以下命令。

```sh
go run .
```

按 `1`–`7` 选层，或按 `/` 搜题，Enter 打开。在题单按 `c` 可继续上次打开的题目，重启训练工具后也能继续。第一次可以从「用 channel 取回计算结果」开始，也可以用 `go run . tui L1-02` 直接进入。[L1-02 题面](practice/l1-02/README.zh-CN.md)

1. 按 `e` 打开自己的答案，在 IDE 中实现并保存。工作文件位于 `.camp/answers/`。
2. 回到题目按 `t` 验题。在测试页按 `f` 跳到失败位置，按 `c` 复制测试日志和相关文件路径。普通测试通过后，再按 `r` 检查竞态。
3. 卡住时按 `h` 看一级提示，或按 `a` 打开导师页。每次验题都会记录答案和输出，按 `l`（小写 L）可查看历史。

## 语言设置

默认使用英文。在题单按 **Shift+L**（英文界面显示 `L Language`）可以在英文和简体中文之间切换。也可以在命令行设置或查看当前语言。

```sh
go run . config language zh-CN
go run . config language en
go run . config language
```

在题单或命令行切换语言，都会把选择保存到当前仓库的 `.camp/language`。最后一条命令显示当前语言。

## 常用命令

已安装 GNU Make 时，在仓库根目录运行 `make` 可查看全部命令。只安装 Go 也能运行下表中的练习和检查。

| 我想做什么 | 使用 Make | 直接使用 Go |
| --- | --- | --- |
| 打开题单 | `make run` | `go run .` |
| 进入一道题 | `make run ID=L1-02` | `go run . tui L1-02` |
| 验收当前答案 | `make grade ID=L1-02` | `go run . test L1-02` |
| 检查答案的竞态 | `make grade-race ID=L1-02` | `go run . test L1-02 --race` |
| 提交前检查训练工具 | `make check` | `go test ./...`、`go vet ./...` |

## 按需阅读

- **选题**　[七层学习路线与推荐的 14 道题](docs/learning-path.zh-CN.md) · [按书籍、平台或课程查题](SOURCES.zh-CN.md)
- **做题**　[快捷键、答题历史与恢复](docs/practice.zh-CN.md)
- **配置编辑器**　[Zed、GoLand、VS Code、SSH 与 AI 导师](docs/ide-and-tutor.zh-CN.md)
- **贡献**　[新增题目、校验题库与维护命令](docs/exercise-format.zh-CN.md)

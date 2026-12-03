# Go 并发练习题库

**181 道本地练习，7 个层级，25 组题源。** 每题都有独立的 Go 包、中文题面、验收测试、三级提示与原始出处。第一次练习可以从[用 channel 取回计算结果](practice/l1-02/README.md)开始。按书籍、平台或课程查找请看[题源索引](SOURCES.md)。

## 开始练习

安装 Go 1.25 或更高版本，在仓库根目录运行：

```sh
go run .
```

按 `1`–`7` 选择层级，或用 `/` 搜题号、关键词，按 Enter 打开。也可以直接进入一道题：

```sh
go run . tui L3-11
```

以[固定数量的 worker](practice/l3-11/README.md)为例，按 **t** 看第一条失败测试，按 **e** 打开 `exercise.go`。保存后回到 TUI 再按 **t**。测试会阻塞一批任务，检查两个 worker 在放行前实际接手了几个任务，并检查返回顺序。普通测试变绿后，按 **r** 跑竞态检测。

| 按键 | 用途 |
| --- | --- |
| `e` | 用编辑器打开自己的答题工作文件。也可以在题面页单击答案文件。 |
| `o` / `v` | 在 TUI 里只读查看题面 / 验收测试。Esc 返回。 |
| `f` | 跳到失败日志里的首个本题位置。答案定位到编辑器，测试定位到只读视图。 |
| `t` / `r` | 运行当前题普通测试 / 竞态检测。测试页用 `[` 和 `]` 查看两种模式各自最近的日志。 |
| `i` | 在题目页、历史列表或历史预览里立即恢复本题的初始答案。 |
| `s` / `l`（小写 L） | 保存答案 / 打开历史。用 ↑↓ 或单击选中记录，Enter 预览。在历史里按 `r` 立即恢复选中版本，按 `d` 立即删除。 |
| `h` | 每按一次多看一级本地提示，最多三级。有失败结果时也会提示先看哪一类证据。 |
| `a` | 进入本题导师页，预览提示词。页内再按 `a` 打开目标 IDE，`c` 复制，`e` 编辑问题，Esc 返回。在「教学」标签也可直接按 `c` 复制。 |
| Tab、↑↓、Esc | 切换题面、测试和教学页，滚动内容，取消当前操作或返回题单。 |

第一次打开答案时，工具会把 `practice/<题号>/exercise.go` 现有的内容导入为初始版本。之后请编辑 `e` 或 `show` 给出的 `.camp/answers/<题号>/exercise.go`。先在 IDE 中保存到磁盘，再按 `s` 留一个版本，或按 `t` 一边验题一边留存提交。初始模板保留了待实现的函数，第一次验题通常会看到红灯。

`i` 优先恢复首次导入的答案。如果那条初始记录已被删除，工具会读取题库目录里的答案模板。恢复会保留本题的其他历史记录，被替换的磁盘内容可在历史里的“恢复前的草稿”找回。

答案版本、验题输出和普通 / 竞态结果通过 Ent 保存在本机 `.camp/answers.db`。修改答案后，旧结果会显示“已改待测”。恢复前会自动留存当前磁盘上的草稿，工作文件丢失时会从最近留存的答案重建。旧版 JSON 成绩也能查看，仅当能核对当时的答案时才提供源码恢复。

恢复前请先保存 IDE 里想保留的编辑。恢复后可在历史面板按 `e` 打开实际的答题文件。若标签仍显示旧内容，Zed 可在该标签的命令面板执行 `editor: reload file`。GoLand 在文件冲突窗口可先比较差异，再选择 **Load FS Changes**。删除历史只移除所选版本及其验题输出，当前答题文件会保留。[Zed 重载文件](https://zed.dev/docs/all-actions) · [GoLand 文件冲突](https://www.jetbrains.com/help/go/file-cache-conflict.html)

在普通终端也可以使用同一套操作。下面的 `12` 请换成该题历史中显示的记录号。

```sh
go run . list 工作池
go run . show L3-11
go run . save L3-11
go run . test L3-11
go run . history L3-11
go run . history L3-11 12
go run . restore L3-11 12
go run . hint L3-11 2
go run . test L3-11 --race
```

## 在自己的 IDE 里打开练习

### Windows + SSH，在本机 Zed 里按键打开

在 Windows 的 Zed 里通过 SSH 打开仓库时，TUI 和 Go 测试都在服务器运行。要让 `e` 直接打开 Windows 上的 Zed，在**本机 PowerShell** 启动下面的连接并保持窗口打开。把 `workspace` 换成 Windows 上能用 `ssh` 登录、且与 Zed 远程工作区一致的 SSH 主机别名。示例中的仓库路径是 `/data/workspace/go-concurrency-camp`。

```powershell
$peer = 'workspace'
ssh -T $peer 'python3 /data/workspace/go-concurrency-camp/tools/zed_ssh.py' |
    & .\tools\zed-bridge.ps1 -Peer $peer
```

看到 `Connected` 后，在 **Zed 的远端终端**里启动练习：

```sh
CAMP_EDITOR=zed-ssh go run . tui L1-01
```

请在本机仓库根目录运行 PowerShell 示例，或将脚本路径改为本机 `zed-bridge.ps1` 的位置。服务器需要 Python 3。在题目页按 `e` 可打开远端答题文件。在导师页按 `a` 时，助手转发一条含题目摘录的 Agent 链接。升级两端脚本后，请重启这条 SSH 连接。本机助手可连续切题，按 Ctrl+C 结束连接。[Zed 远程开发](https://zed.dev/docs/remote-development)

### 本机终端或可调用 IDE 启动器的终端

从仓库根目录任选一条启动命令。启动器需能从运行 TUI 的终端调用。

| 编辑器 | 启动并进入 L1-01 |
| --- | --- |
| Zed | `CAMP_EDITOR=zed go run . tui L1-01` |
| VS Code | `CAMP_EDITOR=code go run . tui L1-01` |
| GoLand | `CAMP_EDITOR=goland go run . tui L1-01` |

打开题目后，单击“实现”一行或按 `e` 就能编辑。看到失败日志时，单击“日志位置”或按 `f` 跳到对应行。Zed 接收 `文件:行:列`，VS Code 使用 `--goto`，GoLand 使用 `--line` 和 `--column`。[Zed CLI](https://zed.dev/docs/reference/cli) · [VS Code CLI](https://code.visualstudio.com/docs/configure/command-line) · [GoLand 启动器](https://www.jetbrains.com/help/go/opening-files.html)

在 IDE 自带的终端中，也可以运行 `go run . show L1-01`，用终端原生的文件链接打开题面、实现或测试。这条入口只需要终端能识别文件路径，适合通过 IDE 远程打开仓库时使用。Zed 和 VS Code 在 macOS 上使用 ⌘+单击，在 Linux 和 Windows 上使用 Ctrl+单击。GoLand 也支持从终端里的路径打开文件。[Zed 终端](https://zed.dev/docs/terminal#path-hyperlinks) · [VS Code 终端](https://code.visualstudio.com/docs/terminal/basics#_links) · [GoLand 终端](https://www.jetbrains.com/help/go/terminal-emulator.html)

选择顺序为 `CAMP_EDITOR`、`VISUAL`、`EDITOR`。三者都为空时，TUI 通过 `TERM_PROGRAM` 识别 Zed 和 VS Code 的集成终端。其他编辑器可以指定启动器，也可传入它需要的参数，例如 `CAMP_EDITOR='hx {file}:{line}:{column}'`。模板里的行列从 1 开始。PowerShell 中可以先设置 `$env:CAMP_EDITOR = 'zed'`，再运行 `go run . tui L1-01`。

## 可选的 AI 导师

在题目页按 `a` 进入导师页。提示词含本题问题、题面、当前磁盘答案和经校验的测试摘录，长材料以省略号标出。按 `c` 可将预览中的提示词复制到剪贴板，或按 `e` 修改问题后用 Enter 保存。SSH 下，`c` 会请求本地终端通过 OSC 52 复制，需客户端终端允许。

导师页显示目标 IDE 及其来源。优先使用 `CAMP_EDITOR`，其次识别集成终端，再读取 `VISUAL`、`EDITOR`。Zed、VS Code 可通过各自的终端标记识别。在 JetBrains 终端里，Windows 可从启动终端的 GoLand 进程识别安装路径，也可通过命令历史目录里的产品名识别 GoLand。普通终端也可以只用 `c`，或在 PowerShell 中设置 `$env:CAMP_EDITOR = 'goland'` 后重新运行。`code`、`zed` 同样可选。

| 目标 | 在导师页再按 `a` |
|---|---|
| Zed | 请求在活动项目窗口的 Agent 面板中预填新草稿。选择 **Zed Agent** 后可使用内置导师，只读辅导可选 **Ask**。[Zed Agent 配置](https://zed.dev/docs/ai/agent-profiles) |
| VS Code 1.140+ | 请求在独立的 **Agents** 窗口预填草稿，由你发送。草稿使用 **No Workspace**，本题资料随提示词传入。旧版可以用 `c` 复制到现有聊天。[VS Code 草稿链接](https://code.visualstudio.com/updates/v1_140#_open-a-new-session-in-the-agents-window-from-a-url) |
| GoLand | 在 GoLand 中打开本题答案。先用 `c` 复制提示词，再粘贴到 **AI Chat**。[GoLand AI Chat](https://www.jetbrains.com/help/ai-assistant/chat-mode.html) |

Zed 每次接收导师链接时都会请求新草稿。请在面板里检查并发送，要延续上下文就在这条对话里追问。Zed CLI 会回报链接是否已交给启动器，SSH 模式下题库收到的是远端助手的转发回执。这个入口没有返回所选 Agent、实际会话 ID、发送状态或回复。Agent 能使用的工具由面板所选配置决定。[Zed 的链接处理](https://github.com/zed-industries/zed/blob/d62d34e7670e83f6972ce583a54530bab66e8d9e/crates/zed/src/zed/open_listener.rs#L617-L641) · [Agent 面板的新对话处理](https://github.com/zed-industries/zed/blob/d62d34e7670e83f6972ce583a54530bab66e8d9e/crates/agent_ui/src/agent_panel.rs#L3642-L3670)

Continue 提供了跨 IDE 的会话管理示例。它的 VS Code 和 JetBrains 插件都连接到 Continue 自己的对话面板，会话 ID 由该面板提供。[Continue 的 VS Code 命令](https://github.com/continuedev/continue/blob/5522c6f44ca0ac3528b37244818fbfa39b5af470/extensions/vscode/src/commands.ts#L379-L392) · [Continue 的 JetBrains 插件](https://github.com/continuedev/continue/blob/5522c6f44ca0ac3528b37244818fbfa39b5af470/extensions/intellij/src/main/resources/META-INF/plugin.xml#L122-L128)

**在练习界面看回答**　设置 `CAMP_AI_MODEL` 后，可在导师页按 Enter 通过 Chat Completions 兼容接口发送当前问题，并在教学页查看回答。

```sh
export CAMP_AI_MODEL='替换为服务提供的模型 ID'
# 默认地址为 https://api.openai.com/v1，可从环境中的 OPENAI_API_KEY 读取密钥。
# 使用其他兼容服务时指定其根地址，并按服务需要设置 CAMP_AI_KEY。
# 例如本机服务：
# export CAMP_AI_BASE_URL='http://127.0.0.1:11434/v1'
go run .
```

使用 API 时，按 `a` 并提交问题会向所选服务发送当前题的任务、实现、测试、最近一次验题状态和输出摘要，以及本题最近三轮对话。对话保存在本次 TUI 会话中。导师会围绕一个可观察的现象提出问题、小实验和修改方向，由你改代码并运行测试。命令行也支持使用该 API 单次提问，例如 `go run . ask L3-11 如何验证同时在工作的数量`。

选题、编辑、本地测试和三级提示均可离线使用。TUI 首次构建需要取得 Go 模块依赖。

## 分层路线

| 层级 | 题数 | 先掌握 | 这一层解决的问题 |
| --- | ---: | --- | --- |
| [L1　goroutine 与 channel 入门](exercises/01-goroutines-and-channels.md) | 20 | Go 函数、循环、切片 | 用 channel 传值、确认完成，判断缓冲、关闭和 nil 的行为。 |
| [L2　共享状态与同步](exercises/02-shared-state.md) | 21 | L1 的收发与等待 | 保护共享状态，让转账、初始化、排队和唤醒在并发下也成立。 |
| [L3　流水线、扇入扇出与工作池](exercises/03-pipelines-and-workers.md) | 28 | L1–L2 | 拆分与汇合任务，控制 worker 数量，在结果乱序到达时保持约定的顺序。 |
| [L4　取消、超时、限流与背压](exercises/04-cancellation-and-limits.md) | 29 | 能独立写出 L3 的工作池 | 处理提前退出、错误传播、速率、在途数量和背压。 |
| [L5　竞态、死锁、泄漏与性能测量](exercises/05-debugging-and-measurement.md) | 27 | L1–L4 的实现经验 | 从等待关系、竞态报告、虚拟时间、基准与执行跟踪解释程序行为。 |
| [L6　经典同步问题与原语实现](exercises/06-synchronization-puzzles.md) | 28 | L2 的同步原语、L5 的交错分析 | 用 Go 实现多角色协议，推理互斥、进展和有界等待。 |
| [L7　工程项目与分布式实验](exercises/07-projects-and-labs.md) | 28 | L3–L5，分布式部分另需 RPC 基础 | 为服务、缓存、爬虫和多节点系统处理取消、过载、重试与状态一致性。 |

## 第一次练习的 14 道题

每层选两题。左边练一个机制，右边把它放到更容易出错的场景里。可以按行往下练，遇到困难时从对应层级补题。

| 练习目标 | 第一道 | 第二道 |
| --- | --- | --- |
| 传值与收尾 | [用 channel 取回计算结果](exercises/01-goroutines-and-channels.md#l1-02) | [两个生产者共用出口](exercises/01-goroutines-and-channels.md#l1-15) |
| 从保护一个值到保护事务 | [并发计数器](exercises/02-shared-state.md#l2-01) | [双账户转账](exercises/02-shared-state.md#l2-09) |
| 从流水线到有界并发 | [整数流水线](exercises/03-pipelines-and-workers.md#l3-07) | [固定数量的 worker](exercises/03-pipelines-and-workers.md#l3-11) |
| 在等待时退出 | [取消一个被阻塞的生成器](exercises/04-cancellation-and-limits.md#l4-03) | [限制同时在途的任务](exercises/04-cancellation-and-limits.md#l4-18) |
| 解释与验证阻塞 | [等待组与满队列互等](exercises/05-debugging-and-measurement.md#l5-07) | [验证“仍在等待”](exercises/05-debugging-and-measurement.md#l5-17) |
| 跨轮次和跨角色同步 | [可重复使用的屏障](exercises/06-synchronization-puzzles.md#l6-01) | [拼出一分子水](exercises/06-synchronization-puzzles.md#l6-11) |
| 端到端的错误与退出 | [受限并发的文件摘要树](exercises/07-projects-and-labs.md#l7-08) | [限时排空任务处理器](exercises/07-projects-and-labs.md#l7-18) |

## 按主题查找

| 想练什么 | 对应题号 |
| --- | --- |
| channel 关闭与生命周期 | [L1-05](exercises/01-goroutines-and-channels.md#l1-05) · [L1-15](exercises/01-goroutines-and-channels.md#l1-15) · [L3-09](exercises/03-pipelines-and-workers.md#l3-09) · [L4-07](exercises/04-cancellation-and-limits.md#l4-07) |
| 顺序、背压与丢弃 | [L3-02](exercises/03-pipelines-and-workers.md#l3-02) · [L3-20](exercises/03-pipelines-and-workers.md#l3-20) · [L3-23](exercises/03-pipelines-and-workers.md#l3-23) · [L4-24](exercises/04-cancellation-and-limits.md#l4-24) · [L7-04](exercises/07-projects-and-labs.md#l7-04) |
| Mutex、Cond、Once、atomic | [L2-01](exercises/02-shared-state.md#l2-01) · [L2-10](exercises/02-shared-state.md#l2-10) · [L2-14](exercises/02-shared-state.md#l2-14) · [L5-12](exercises/05-debugging-and-measurement.md#l5-12) · [L5-14](exercises/05-debugging-and-measurement.md#l5-14) |
| context、errgroup 与提前返回 | [L4-08](exercises/04-cancellation-and-limits.md#l4-08) · [L4-09](exercises/04-cancellation-and-limits.md#l4-09) · [L4-12](exercises/04-cancellation-and-limits.md#l4-12) · [L4-14](exercises/04-cancellation-and-limits.md#l4-14) · [L4-29](exercises/04-cancellation-and-limits.md#l4-29) |
| 信号量、限速与合批 | [L4-18](exercises/04-cancellation-and-limits.md#l4-18) · [L4-19](exercises/04-cancellation-and-limits.md#l4-19) · [L4-20](exercises/04-cancellation-and-limits.md#l4-20) · [L4-21](exercises/04-cancellation-and-limits.md#l4-21) · [L4-25](exercises/04-cancellation-and-limits.md#l4-25) |
| singleflight、缓存和请求合并 | [L7-12](exercises/07-projects-and-labs.md#l7-12) · [L7-14](exercises/07-projects-and-labs.md#l7-14) · [L7-15](exercises/07-projects-and-labs.md#l7-15) · [L7-16](exercises/07-projects-and-labs.md#l7-16) |
| 数据竞争、死锁与 goroutine 泄漏 | [L5-04](exercises/05-debugging-and-measurement.md#l5-04) · [L5-07](exercises/05-debugging-and-measurement.md#l5-07) · [L5-08](exercises/05-debugging-and-measurement.md#l5-08) · [L5-11](exercises/05-debugging-and-measurement.md#l5-11) · [L5-15](exercises/05-debugging-and-measurement.md#l5-15) |
| 虚拟时间、性能测量与跟踪 | [L5-16](exercises/05-debugging-and-measurement.md#l5-16) · [L5-17](exercises/05-debugging-and-measurement.md#l5-17) · [L5-19](exercises/05-debugging-and-measurement.md#l5-19) · [L5-25](exercises/05-debugging-and-measurement.md#l5-25) · [L5-26](exercises/05-debugging-and-measurement.md#l5-26) |
| 经典同步与面试题 | [L1-09](exercises/01-goroutines-and-channels.md#l1-09) · [L2-21](exercises/02-shared-state.md#l2-21) · [L3-16](exercises/03-pipelines-and-workers.md#l3-16) · [L6-10](exercises/06-synchronization-puzzles.md#l6-10) · [L6-11](exercises/06-synchronization-puzzles.md#l6-11) · [L6-25](exercises/06-synchronization-puzzles.md#l6-25) |
| MapReduce、Raft 与分片 | [L7-23](exercises/07-projects-and-labs.md#l7-23) · [L7-24](exercises/07-projects-and-labs.md#l7-24) · [L7-25](exercises/07-projects-and-labs.md#l7-25) · [L7-26](exercises/07-projects-and-labs.md#l7-26) · [L7-27](exercises/07-projects-and-labs.md#l7-27) · [L7-28](exercises/07-projects-and-labs.md#l7-28) |

## 怎样动手与自测

在 TUI 中按 `o` 阅读任务，按 `v` 查看断言，按 `e` 编辑答案。验题器从本次提交取出答案，在临时 Go 模块里与题库登记的测试、辅助代码一同运行。修改或增添测试会阻止验题，原因可以在日志里查看。

下面两条命令针对单题运行。L7 末尾的 MIT 系列分别把任务租约、条件写入、投票、快照、请求去重和分片安装提取为本地里程碑。原课程的多进程和多节点验收，以及完整项目的后续要求，保留在对应题源。

```sh
go run . test L3-11
go run . test L3-11 --race
```

测试时可以先让一个 worker 停在可控制的 channel 上，断言此刻的状态，再放行并等待退出。竞态检测只覆盖实际跑到的路径，顺序、是否漏项和能否退出还要独立断言。旧题涉及循环变量捕获时要检查 go.mod 的语言版本，虚拟时间题按 Go 1.25 及以上的 testing/synctest API 编写。 [竞态检测器](https://go.dev/doc/articles/race_detector) · [Go 1.22 循环变量](https://go.dev/blog/loopvar-preview) · [testing/synctest](https://go.dev/blog/testing-time)

## 扩展题库与工具

添加 Go 题时，按贡献约定提交题面、初始答案和验收文件。人工贡献和后续出题 skill 可以使用同一套格式和校验命令。[题型接口与贡献格式](docs/exercise-format.md)

| 代码位置 | 职责 |
| --- | --- |
| `internal/tui`、`internal/cli` | 终端界面、按键和命令行入口。 |
| `internal/ide` | 打开文件和定位行列、在支持的 Agent 中打开提问草稿。 |
| `internal/camp` | 定义题型和验收接口，管理答题工作文件和恢复操作。`main.go` 负责注册启用的题型。 |
| `internal/history`、`internal/ent/schema` | 读写 SQLite 中的答案版本、验题结果和日志，以及对应的 Ent 模型。 |
| `internal/tutor` | 组装经校验的学习材料，调用配置的 AI 服务。 |

在仓库根目录运行 `go test ./...` 可检查训练工具与题库基准。修改 Ent 模型后运行 `go generate ./internal/ent`。当前生成代码使用 Go 1.25.11 和 Ent v0.14.5。

## 收录口径

检索截至 **2026-12-03**。公开可定位的原题、练习模板、书后题与课程实验按验收目标归并，同一道题的语言版本或多份参考实现只计一次。少量官方案例改编标在题卡出处。公开题库还会更新，当前可复核的覆盖范围见[逐项题源清单](SOURCES.md)。

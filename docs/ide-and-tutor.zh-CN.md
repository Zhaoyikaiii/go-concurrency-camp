# 编辑器与 AI 导师

[English](ide-and-tutor.md) · 简体中文

## 本机编辑器

在 macOS 或 Linux 的仓库根目录任选一条命令。Windows PowerShell 中先设置 `$env:CAMP_EDITOR`，例如 `$env:CAMP_EDITOR = 'code'`，再运行 `go run . tui L1-01`。训练营会在终端的 `PATH` 中查找启动器。在 macOS 上，如果找不到 `zed` 命令，训练营会向系统查询已注册的 Zed 应用，使用它自带的启动器。

| 编辑器 | 启动并进入 L1-01 |
| --- | --- |
| Zed | `CAMP_EDITOR=zed go run . tui L1-01` |
| VS Code | `CAMP_EDITOR=code go run . tui L1-01` |
| GoLand | `CAMP_EDITOR=goland go run . tui L1-01` |

打开题目后，单击“实现”一行或按 `e` 就能编辑。看到失败日志时，单击“日志位置”或按 `f` 跳到对应行。Zed 接收 `文件:行:列`，VS Code 使用 `--goto`，GoLand 使用 `--line` 和 `--column`。[Zed CLI](https://zed.dev/docs/reference/cli) · [VS Code CLI](https://code.visualstudio.com/docs/configure/command-line) · [GoLand 启动器](https://www.jetbrains.com/help/go/opening-files.html)

在 IDE 自带的终端中，也可以运行 `go run . show L1-01`，用终端原生的文件链接打开题面、实现或测试。这条入口只需要终端能识别文件路径，适合通过 IDE 远程打开仓库时使用。Zed 和 VS Code 在 macOS 上使用 ⌘+单击，在 Linux 和 Windows 上使用 Ctrl+单击。GoLand 也支持从终端里的路径打开文件。[Zed 终端](https://zed.dev/docs/terminal#path-hyperlinks) · [VS Code 终端](https://code.visualstudio.com/docs/terminal/basics#_links) · [GoLand 终端](https://www.jetbrains.com/help/go/terminal-emulator.html)

选择顺序为 `CAMP_EDITOR`、`VISUAL`、`EDITOR`。三者都为空时，TUI 通过 `TERM_PROGRAM` 识别 Zed 和 VS Code 的集成终端。其他编辑器可以指定启动器，也可传入它需要的参数，例如 `CAMP_EDITOR='hx {file}:{line}:{column}'`。模板里的行列从 1 开始。

## Windows + SSH，在本机 Zed 里按键打开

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

在导师页按 Enter 提交时，会向配置的 API 服务发送当前题的任务、实现、测试、最近一次验题状态和输出摘要，以及本题最近三轮对话。教学标签按 TUI 会话和题号展示对话，问答保存在本机 `.camp/answers.db`。导师会围绕一个可观察的现象提出问题、小实验和修改方向，由你改代码并运行测试。命令行也支持使用该 API 单次提问，例如 `go run . ask L3-11 如何验证同时在工作的数量`。

选题、编辑、本地测试和三级提示均可离线使用。TUI 首次构建需要取得 Go 模块依赖。

## 在 Codex 里讨论当前练习

在仓库根目录运行以下命令，把训练营注册为 Codex 的本地 stdio MCP 服务，再打开一道题。SSH 环境中，服务和 TUI 应指向远端的同一份仓库。

```sh
make mcp-add
go run . tui L1-01
```

也可以直接用 Codex CLI 注册，命令为 `codex mcp add camp -- go -C "$PWD" run . mcp`。

MCP 服务启动时读取当前仓库的语言设置（`.camp/language`，默认英语），用它向客户端提供服务说明、工具描述和参数说明。切换语言后，重新连接训练营 MCP 服务即可刷新这些说明。发回 TUI 的答复应使用原问题记录的语言。

在另一个终端打开 Codex，问「看看我正在做的题，结合刚才的测试，只给一个排查方向，把回复也发回训练营」。`camp_get_context` 会读取磁盘上已保存的答案、校验过的题面和测试、已看的提示、普通与竞态结果，以及本题最近三轮问答。`changed` 表示代码或验题材料已经变化，输出属于上次测试。只有一个打开的题目时可以省略参数，同时开着多个 TUI 时按返回的 `session_id` 选择。单独提供 `lesson_id` 也能离线查题。

打开题目会生成正整数 `request_id`，并记下该窗口使用的语言。在导师页按 `e` 修改问题并按 Enter 保存，会生成新编号。对已回答的问题再次按 Enter 向 API 导师发送，会使用当前答案和验题结果开启新一轮提问。

`camp_reply` 接收原问题编号和 `text`。`queued` 表示回复已保存，可在原 TUI 会话中查看。切题或返回题单后，重新打开原题的「教学」标签即可看到回复。每个问题可收一条最终答复，原文重发会得到同一回执。原窗口正常退出后，新回复会返回离线错误。窗口异常退出时，心跳会在一分钟内到期。

想听第二意见时，在 Codex 中说「也请训练营导师看看」。`camp_ask_tutor` 会把该题上下文和追问发送给配置的 `CAMP_AI_MODEL`，将建议返回 Codex，由 Codex 汇总。传入原 `request_id` 可锁定问题，再传入 `camp_get_context` 返回的 `answer_sha256` 可确保使用同一版答案。前两个工具只访问本机数据。

要启用第二意见，在启动 Codex 的终端导出模型设置，在 Codex 配置里给已注册的 `[mcp_servers.camp]` 增加以下一行，让 MCP 子进程取得它们。使用 OpenAI 默认服务时，也可以按需把 `OPENAI_API_KEY` 加入列表。密钥保存在环境变量中。修改后重新连接 MCP 服务。[Codex MCP 配置](https://developers.openai.com/codex/mcp/)

```toml
env_vars = ["CAMP_AI_MODEL", "CAMP_AI_BASE_URL", "CAMP_AI_KEY"]
```

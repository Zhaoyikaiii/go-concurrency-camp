# 编辑器与 AI 导师

[English](ide-and-tutor.md) · 简体中文

## 本机编辑器

在 macOS 或 Linux 的仓库根目录任选一条命令。Windows PowerShell 中先设置 `$env:CAMP_EDITOR`，例如 `$env:CAMP_EDITOR = 'code'`，再运行 `go run . tui L1-01`。启动器需能从运行 TUI 的终端调用。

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

在导师页按 Enter 提交时，会向配置的 API 服务发送当前题的任务、实现、测试、最近一次验题状态和输出摘要，以及本题最近三轮对话。对话保存在本次 TUI 会话中。导师会围绕一个可观察的现象提出问题、小实验和修改方向，由你改代码并运行测试。命令行也支持使用该 API 单次提问，例如 `go run . ask L3-11 如何验证同时在工作的数量`。

选题、编辑、本地测试和三级提示均可离线使用。TUI 首次构建需要取得 Go 模块依赖。

# Editors and the AI tutor

English · [Simplified Chinese](ide-and-tutor.zh-CN.md)

## Local editors

Run `go run . tui L1-01` from the repository. The camp checks which editors can open your exercise. In the catalog, press `E` to choose an editor and remember it for this checkout.

```sh
go run . config editor        # Show the saved choice and available editor IDs
go run . config editor zed    # Save this ID if discovery lists it
go run . config editor auto   # Clear the preference
```

The camp stores the chosen ID and its update time in `.camp/answers.db`. It checks availability again before opening a file or a mentor draft. It tries the saved choice, the current IDE terminal, then a usable `VISUAL` or `EDITOR` setting. With one available editor it opens directly. With several and no matching preference it offers a picker. Enter saves your selection and continues the original action.

Click the implementation row or press `e` to edit. Click the location in a failed test log or press `f` to jump to that line. Zed accepts `file:line:column`, VS Code uses `--goto`, and GoLand uses `--line` and `--column`. [Zed CLI](https://zed.dev/docs/reference/cli) · [VS Code CLI](https://code.visualstudio.com/docs/configure/command-line) · [GoLand launcher](https://www.jetbrains.com/help/go/opening-files.html)

You can also run `go run . show L1-01` in your IDE terminal and follow its native links to the brief, implementation, or tests. This works with remote repositories when the terminal recognizes file paths. In Zed and VS Code, use ⌘+click on macOS or Ctrl+click on Linux and Windows. GoLand supports file links in its terminal as well. [Zed terminal](https://zed.dev/docs/terminal#path-hyperlinks) · [VS Code terminal](https://code.visualstudio.com/docs/terminal/basics#_links) · [GoLand terminal](https://www.jetbrains.com/help/go/terminal-emulator.html)

Discovery checks the registered launcher names on the terminal’s PATH. It also asks macOS Launch Services for apps registered to edit the exercise type, Windows for the file type’s Edit action, or a Linux desktop for its registered IDEs and text editors when GIO and its Python bindings are available. Apps discovered through their file association can open files. Line jumps and native chat drafts use the corresponding CLI adapter. A custom shell editor can use arguments, for example `VISUAL='hx {file}:{line}:{column}'`. Line and column numbers start at 1.

## Use a local Zed window from Windows over SSH

When Zed on Windows opens this repository over SSH, the terminal UI and Go tests run on the server. To have `e` open your Windows Zed window, start the following connection in **local PowerShell** and keep it open. Replace `workspace` with the SSH alias used by your Zed remote workspace. This example uses `/data/workspace/go-concurrency-camp` on the server.

```powershell
$peer = 'workspace'
ssh -T $peer 'python3 /data/workspace/go-concurrency-camp/tools/zed_ssh.py' |
    & .\tools\zed-bridge.ps1 -Peer $peer
```

After you see `Connected`, start an exercise in **Zed’s remote terminal**.

```sh
go run . config editor zed-ssh
go run . tui L1-01
```

Run the PowerShell example from the local repository root, or adjust the path to `zed-bridge.ps1`. The server needs Python 3. Press `e` to open the remote answer file. Pressing `a` on the tutor page forwards an Agent link containing excerpts from the exercise. Restart the SSH connection after updating the scripts at both ends. The helper can serve multiple exercises until you press Ctrl+C. [Zed remote development](https://zed.dev/docs/remote-development)

## Optional AI tutor

Press `a` in an exercise to preview the tutor prompt. It includes your question, the brief, the answer on disk, and verified test excerpts. Ellipses mark omissions from long files. Press `c` to copy the preview, or `e` to change your question and Enter to save it. Over SSH, copying asks the local terminal to accept an OSC 52 clipboard request.

The tutor page shows the chosen IDE and the source of the selection. The SSH relay appears as `zed-ssh` while it is connected to this checkout. In a JetBrains terminal on Windows the camp can also discover GoLand from its parent process. Press `c` to copy the prompt in any terminal.

| Target | Press `a` again on the tutor page |
|---|---|
| Zed | Request a new draft in the active project window’s Agent panel. Select **Zed Agent** for the built-in tutor, or **Ask** for read-only coaching. [Zed Agent profiles](https://zed.dev/docs/ai/agent-profiles) |
| VS Code 1.140+ | Prefill a draft in the separate **Agents** window for you to send. The draft uses **No Workspace** and includes the exercise material in its prompt. On earlier versions, press `c` and paste into an existing chat. [VS Code draft links](https://code.visualstudio.com/updates/v1_140#_open-a-new-session-in-the-agents-window-from-a-url) |
| GoLand | Open the answer in GoLand. Use `c` to copy the prompt and paste it into **AI Chat**. [GoLand AI Chat](https://www.jetbrains.com/help/ai-assistant/chat-mode.html) |

Each time Zed receives a tutor link, it requests a new draft. Review and send it in the panel, and use the same conversation for follow-up questions. The Zed CLI reports whether it handed the link to the launcher. Over SSH, the camp receives the remote helper’s forwarding receipt. The selected agent, session ID, delivery status, and reply are available only within the IDE. Agent tools depend on the active profile. [Zed link handling](https://github.com/zed-industries/zed/blob/d62d34e7670e83f6972ce583a54530bab66e8d9e/crates/zed/src/zed/open_listener.rs#L617-L641) · [New conversations in the Agent panel](https://github.com/zed-industries/zed/blob/d62d34e7670e83f6972ce583a54530bab66e8d9e/crates/agent_ui/src/agent_panel.rs#L3642-L3670)

Continue illustrates another approach to cross-IDE sessions. Its VS Code and JetBrains plugins connect to Continue’s own chat panel, which supplies the session ID. [Continue commands for VS Code](https://github.com/continuedev/continue/blob/5522c6f44ca0ac3528b37244818fbfa39b5af470/extensions/vscode/src/commands.ts#L379-L392) · [Continue integration for JetBrains](https://github.com/continuedev/continue/blob/5522c6f44ca0ac3528b37244818fbfa39b5af470/extensions/intellij/src/main/resources/META-INF/plugin.xml#L122-L128)

**Read replies inside the camp.** Set `CAMP_AI_MODEL` and press Enter on the tutor page to send your question through a Chat Completions-compatible API. The reply appears in the coaching tab.

```sh
export CAMP_AI_MODEL='your-provider-model-id'
# The default endpoint is https://api.openai.com/v1 and can use OPENAI_API_KEY.
# For another compatible service, set its base URL and CAMP_AI_KEY if required.
# Example for a local server:
# export CAMP_AI_BASE_URL='http://127.0.0.1:11434/v1'
go run .
```

An API submission sends the current task, answer, tests, latest test status and an excerpt of its output, and the last three exchanges for this exercise. The coaching tab shows conversations by TUI session and exercise. Questions and replies are stored locally in `.camp/answers.db`. The tutor suggests a question, a small experiment, and a direction to try. You edit the code and run the tests. For a single question from the shell, try `go run . ask L3-11 "How can I verify how many workers are active?"`.

Exercise selection, editing, local tests, and all three hints work offline. The first build needs access to the Go module dependencies.

## Discuss the current exercise in Codex

From the repository root, register the camp as a local stdio MCP server and open an exercise. Over SSH, run the server against the same remote checkout as the TUI.

```sh
codex mcp add camp -- go -C "$PWD" run . mcp
go run . tui L1-01
```

At startup the MCP server reads `.camp/language` (English by default) to choose the language for its instructions, tool descriptions, and parameter descriptions. After switching languages, reconnect the camp server to refresh those descriptions. Replies to the TUI should use the language recorded with the original question.

In another terminal, ask Codex “Look at my current exercise and the last test. Suggest one thing to check and send it back to the camp.” `camp_get_context` reads the saved answer, verified brief and tests, revealed hints, standard and race results, and the last three exchanges. A `changed` result describes a previous version. With one active exercise, the tool needs no arguments. With several TUIs open, choose a `session_id` from the returned list. An explicit `lesson_id` also works without a TUI.

Opening an exercise creates a positive `request_id` and records that window’s language. On the tutor page, press `e` and save with Enter to publish a new question. Pressing Enter to send an already answered question to the API tutor starts a new round with the current answer and grades.

`camp_reply` takes the original `request_id` and `text`. A `queued` receipt means that the answer was saved for the live TUI session. You can return to the original exercise to read it after switching exercises or visiting the catalog. Each question accepts one final answer. Retrying identical text returns the original receipt. New replies to a closed session are rejected. After an unexpected exit, its heartbeat expires within one minute.

For a second opinion, ask Codex to consult the camp tutor. `camp_ask_tutor` sends the exercise context and question to the configured `CAMP_AI_MODEL` provider and returns its advice to Codex. Pass the original `request_id` to pin the question and the `answer_sha256` from `camp_get_context` to require the same saved answer. Reading context and delivering replies use local storage.

To enable the second opinion, export the tutor settings in the terminal that launches Codex. Add this line to the registered `[mcp_servers.camp]` section in your Codex configuration. Include `OPENAI_API_KEY` if you use that variable with the default OpenAI endpoint. Reconnect the MCP server after changing its environment. [Codex MCP configuration](https://developers.openai.com/codex/mcp/)

```toml
env_vars = ["CAMP_AI_MODEL", "CAMP_AI_BASE_URL", "CAMP_AI_KEY"]
```

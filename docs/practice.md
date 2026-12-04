# Practice and answer history

English · [Simplified Chinese](practice.zh-CN.md)

## Exercise shortcuts

| Key | Action |
| --- | --- |
| `e` | Open your working answer in your editor. Clicking its filename in the brief also opens it. |
| `o` / `v` | Read the brief or acceptance tests in the terminal. Press Esc to return. |
| `f` | Jump to the first location in the failure log for this exercise. Answers open in your editor and tests open in the read-only viewer. |
| `t` / `r` | Run the normal tests or the race detector. On the test tab, use `[` and `]` to view the latest log for each mode. |
| `c` | On the test tab, copy the selected run’s log and the repository-relative paths to the brief, working answer, and tests. The error location includes a line number when available. |
| `n` / `N` | From any exercise tab, `n` opens the next brief once your current answer passes in the selected test mode (normal or race). `N` opens the previous brief at any time. Both follow the filtered exercise list. |
| `i` | Restore the initial answer immediately from the lesson, revision list, or revision preview. |
| `s` / `l` (lowercase L) | Save an answer or open its history. Select a revision with ↑↓ or a click and press Enter to preview it. In history, `r` restores the selection immediately and `d` deletes it. |
| `h` | Reveal the next local hint, up to three. After a failure, the hint also suggests which evidence to look at. |
| `a` | Preview the tutor prompt. Press `a` again to open the target IDE, `c` to copy, `e` to edit your question, or Esc to return. You can also copy directly from the tutor tab with `c`. |
| Tab, ↑↓, Esc | Switch between brief, tests, and coaching, scroll content, cancel an operation, or return to the catalog. |

## Save and restore answers

The first time you open an answer, the camp imports the current `practice/<exercise-id>/exercise.go` as its initial revision. Edit the `.camp/answers/<exercise-id>/exercise.go` path shown by `e` or `show`. Save to disk in your IDE, then press `s` to keep a revision or `t` to test and record the submission. Starter functions are intentionally incomplete, so the first run will usually fail.

Press `i` to restore the first imported answer. If that revision was deleted, the camp reads the starter file in the exercise directory. Other revisions remain in history, and you can recover the previous contents of the working file from **Draft before restore**.

Ent stores answer revisions, logs, and separate normal and race results in `.camp/answers.db`. Editing an answer marks its earlier result **Changed since test**. Restoring a revision backs up your current draft. If the working file goes missing, the camp recreates it from the latest saved answer. Older JSON results remain visible and can be restored when their original source can be verified.

Save any pending IDE edits before restoring. Afterwards, press `e` in history to open the working file. If Zed still shows stale text, run `editor: reload file` in that tab’s command palette. In GoLand, compare the file conflict and choose **Load FS Changes**. Deleting a revision removes its saved source and log and leaves the working file in place. [Zed reload action](https://zed.dev/docs/all-actions) · [GoLand file conflicts](https://www.jetbrains.com/help/go/file-cache-conflict.html)

## Command-line practice

The same actions are available from a shell. Replace `12` with a revision ID from the exercise’s history.

```sh
go run . list worker
go run . show L3-11
go run . save L3-11
go run . test L3-11
go run . history L3-11
go run . history L3-11 12
go run . restore L3-11 12
go run . hint L3-11 2
go run . test L3-11 --race
```

## Work on an exercise and test it

Press `o` to read the task, `v` to inspect assertions, and `e` to edit. The grader runs the submitted answer in a temporary Go module with the registered tests and helpers. Changing or adding tests blocks grading and puts the reason in the log.

In a test, block a worker on a channel you control, assert the intermediate state, then release it and wait for it to exit. The race detector only covers executed paths. Check order, completeness, and shutdown with separate assertions. For older loop-capture questions, inspect the language version in `go.mod`. Virtual-time exercises use the Go 1.25+ `testing/synctest` API. [Race detector](https://go.dev/doc/articles/race_detector) · [Go 1.22 loop variables](https://go.dev/blog/loopvar-preview) · [testing/synctest](https://go.dev/blog/testing-time)

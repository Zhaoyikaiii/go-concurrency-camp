# Go Concurrency Camp

English · [Simplified Chinese](README.zh-CN.md)

Practice Go concurrency with 181 exercises across seven levels, from goroutines and channels to worker pools, race detection, and distributed systems labs. Each exercise includes a Go starter file, acceptance tests, and three hints.

## Get started

Install Go 1.25 or later and run the following command from the repository root.

```sh
go run .
```

Press `1`–`7` to choose a level, or `/` to search. Press Enter to open the selected exercise. From the catalog, press `c` to continue the last exercise you opened, even after restarting the trainer. For a first exercise, try returning a sum over a channel. Open it directly with `go run . tui L1-02`. [L1-02 exercise brief](practice/l1-02/README.md)

1. Press `e` to open your working answer in your editor. Implement the function and save the file under `.camp/answers/`.
2. Return to the exercise and press `t` to test. On the test tab, press `f` to jump to a failure or `c` to copy the test log and related file paths. Once the tests pass, press `r` to run the race detector.
3. Press `h` for a hint or `a` to open the tutor. Each test run records the submitted answer and output. Press `l` (lowercase L) to view the history.

## Language

English is the default. In the exercise catalog, press **Shift+L** (`L Language`) to switch between English and Simplified Chinese. You can also change or check the language from the shell.

```sh
go run . config language zh-CN
go run . config language en
go run . config language
```

Both the terminal UI and the CLI save your selection in `.camp/language` for this repository. The last command prints the current language.

## Common commands

With GNU Make installed, run `make` in the repository root to see the available commands. The same exercises and checks can also be run with Go.

| Task | Make | Go |
| --- | --- | --- |
| Open the catalog | `make run` | `go run .` |
| Open an exercise | `make run ID=L1-02` | `go run . tui L1-02` |
| Test your answer | `make grade ID=L1-02` | `go run . test L1-02` |
| Check for data races | `make grade-race ID=L1-02` | `go run . test L1-02 --race` |
| Check the trainer before submitting changes | `make check` | `go test ./...` and `go vet ./...` |

## Guides

- **Choose an exercise.** [Seven-level learning path and 14 suggested exercises](docs/learning-path.md) · [Browse by book, platform, or course](SOURCES.md)
- **Work on an exercise.** [Keyboard shortcuts, answer history, and restores](docs/practice.md)
- **Configure your editor.** [Zed, GoLand, VS Code, SSH, and the AI tutor](docs/ide-and-tutor.md)
- **Contribute.** [Add exercises, verify grading materials, and maintain the trainer](docs/exercise-format.md)

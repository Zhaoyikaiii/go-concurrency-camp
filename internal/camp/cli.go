package camp

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

const help = `Go 并发训练营
  go run .                    打开 TUI
  go run . tui L3-11          直接打开一题
  go run . list [关键词]      查题
  go run . show L3-11         看本地任务与文件位置
  go run . test L3-11 [--race] 运行该题的测试
  go run . hint L3-11 [1-3]   查看分步提示
  go run . ask L3-11 [问题]   向已配置的 AI 导师提问`

func latest(root string, l Lesson) Result {
	normal, race := ReadResult(root, l, false), ReadResult(root, l, true)
	if race.At.After(normal.At) {
		return race
	}
	return normal
}

func Main(ctx context.Context, args []string, in io.Reader, out, errOut io.Writer) int {
	if len(args) > 0 && (args[0] == "help" || args[0] == "--help" || args[0] == "-h") {
		fmt.Fprintln(out, help)
		return 0
	}
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	root, err := FindRoot(cwd)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	c, err := Load(root)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	if len(args) == 0 {
		args = []string{"tui"}
	}
	if args[0] == "list" {
		for _, l := range c.Filter(strings.Join(args[1:], " ")) {
			fmt.Fprintf(out, "%s  %s\n", l.ID, l.Title)
		}
		return 0
	}
	if args[0] == "tui" {
		m := newUI(ctx, c, cwd)
		if len(args) > 2 {
			fmt.Fprintln(errOut, help)
			return 2
		}
		if len(args) == 2 {
			l, e := c.Find(args[1])
			if e != nil {
				fmt.Fprintln(errOut, e)
				return 2
			}
			m.open(l)
		}
		_, e := tea.NewProgram(m, tea.WithContext(ctx), tea.WithAltScreen(), tea.WithInput(in), tea.WithOutput(out)).Run()
		if e != nil && ctx.Err() == nil {
			fmt.Fprintln(errOut, e)
			return 1
		}
		return 0
	}
	if len(args) < 2 {
		fmt.Fprintln(errOut, help)
		return 2
	}
	l, err := c.Find(args[1])
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 2
	}
	switch args[0] {
	case "show":
		fmt.Fprintf(out, "%s　%s\n\n%s\n\n%s\n\n", l.ID, l.Title, l.Goal, l.Contract)
		for _, f := range lessonFiles {
			fmt.Fprintf(out, "%s  %s\n", f.label, filepath.Join(l.Dir, f.name))
		}
	case "test":
		race := len(args) == 3 && args[2] == "--race"
		if len(args) > 2 && !race {
			fmt.Fprintln(errOut, help)
			return 2
		}
		r, e := Run(ctx, root, l, race)
		if e != nil {
			fmt.Fprintln(errOut, e)
			return 1
		}
		fmt.Fprintf(out, "%s　%s\n%s", l.ID, label(r), plain(r.Output))
		if r.State != "green" {
			return 1
		}
	case "hint":
		level := 1
		if len(args) > 2 {
			level, err = strconv.Atoi(args[2])
			if err != nil || level < 1 || level > 3 || len(args) > 3 {
				fmt.Fprintln(errOut, "提示级别是 1、2 或 3")
				return 2
			}
		}
		fmt.Fprintln(out, Hint(l, level, latest(root, l)))
	case "ask":
		tutor, e := TutorFromEnv()
		if e != nil {
			fmt.Fprintln(errOut, e)
			return 1
		}
		reply, e := tutor.Guide(ctx, l, latest(root, l), 1, strings.Join(args[2:], " "), nil)
		if e != nil {
			fmt.Fprintln(errOut, e)
			return 1
		}
		fmt.Fprintln(out, plain(reply))
	default:
		fmt.Fprintln(errOut, help)
		return 2
	}
	return 0
}

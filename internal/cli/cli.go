package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/campmcp"
	"concurrency.camp/internal/i18n"
	"concurrency.camp/internal/tui"
)

func help() string { return i18n.Text("cli.help") }

type usageError struct{}

func (usageError) Error() string { return help() }

var errUsage = usageError{}
var errRed = errors.New("tests failed")

type session struct {
	ctx  context.Context
	root string
	out  io.Writer
}

var commands = map[string]func(session, camp.Lesson, []string) error{
	"show": session.show, "test": session.test, "hint": session.hint, "ask": session.ask,
	"history": session.history, "save": session.save, "restore": session.restore,
}

func Main(ctx context.Context, exercises camp.Registry, args []string, in io.Reader, out, errOut io.Writer) int {
	if len(args) > 0 && (args[0] == "help" || args[0] == "--help" || args[0] == "-h") {
		usage := i18n.English("cli.help")
		if root, err := exercises.FindRoot("."); err == nil && i18n.Load(root) == nil {
			usage = help()
		}
		fmt.Fprintln(out, usage)
		return 0
	}
	err := dispatch(ctx, exercises, args, in, out)
	if err == nil {
		return 0
	}
	if !errors.Is(err, errRed) {
		fmt.Fprintln(errOut, err)
	}
	if errors.Is(err, errUsage) || errors.As(err, new(unknownLesson)) {
		return 2
	}
	return 1
}

func dispatch(ctx context.Context, exercises camp.Registry, args []string, in io.Reader, out io.Writer) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	root, err := exercises.FindRoot(cwd)
	if err != nil {
		return err
	}
	localeErr := i18n.Load(root)
	// A valid new choice can repair a malformed saved preference.
	if len(args) == 3 && args[0] == "config" && args[1] == "language" {
		if err := i18n.Set(root, args[2]); err != nil {
			return err
		}
		fmt.Fprintln(out, i18n.Current())
		return nil
	}
	if localeErr != nil {
		return localeErr
	}
	if len(args) > 0 && args[0] == "config" && (len(args) < 2 || args[1] != "editor") {
		if len(args) != 2 || args[1] != "language" {
			return errUsage
		}
		fmt.Fprintln(out, i18n.Current())
		return nil
	}
	c, err := exercises.Load(root)
	if err != nil {
		return err
	}
	return execute(ctx, c, cwd, args, in, out)
}

type unknownLesson struct{ error }

func execute(ctx context.Context, c camp.Catalog, cwd string, args []string, in io.Reader, out io.Writer) error {
	if len(args) == 0 {
		return tui.Run(ctx, c, cwd, nil, in, out)
	}
	name, tail := args[0], args[1:]
	if name == "config" && len(tail) > 0 && tail[0] == "editor" {
		return configureEditor(ctx, c, tail[1:], out)
	}
	if name == "mcp" {
		if len(tail) != 0 {
			return errUsage
		}
		return campmcp.Run(ctx, c, in, out)
	}
	if name == "tui" {
		return openTUI(ctx, c, cwd, tail, in, out)
	}
	if name == "list" {
		for _, l := range c.Filter(strings.Join(tail, " ")) {
			fmt.Fprintf(out, "%s  %s\n", l.ID, l.Title)
		}
		return nil
	}
	cmd, ok := commands[name]
	if !ok || len(tail) == 0 {
		return errUsage
	}
	l, err := c.Find(tail[0])
	if err != nil {
		return unknownLesson{err}
	}
	return cmd(session{ctx, c.Root, out}, l, tail[1:])
}

func openTUI(ctx context.Context, c camp.Catalog, cwd string, args []string, in io.Reader, out io.Writer) error {
	if len(args) == 0 {
		return tui.Run(ctx, c, cwd, nil, in, out)
	}
	if len(args) != 1 {
		return errUsage
	}
	l, err := c.Find(args[0])
	if err != nil {
		return unknownLesson{err}
	}
	return tui.Run(ctx, c, cwd, &l, in, out)
}

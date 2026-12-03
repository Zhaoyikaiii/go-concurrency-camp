package cli

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/i18n"
	"concurrency.camp/internal/tutor"
)

func (s session) show(l camp.Lesson, args []string) error {
	if len(args) != 0 {
		return errUsage
	}
	p, err := camp.EnsureAnswer(s.ctx, s.root, l)
	if err != nil {
		return err
	}
	fmt.Fprintf(s.out, i18n.Text("cli.lesson.details"), l.ID, l.Title, l.Goal, l.Contract, filepath.Join(l.Dir, l.BriefFile()), p, filepath.Join(l.Dir, l.TestFile()))
	return nil
}

func (s session) test(l camp.Lesson, args []string) error {
	race := len(args) == 1 && args[0] == "--race"
	if len(args) > 0 && !race {
		return errUsage
	}
	r, err := camp.Run(s.ctx, s.root, l, race)
	if err != nil {
		return err
	}
	fmt.Fprintf(s.out, "%s　%s\n%s", l.ID, camp.Label(r), camp.Plain(r.Output))
	if r.State != "green" {
		return errRed
	}
	return nil
}

func (s session) latest(l camp.Lesson) camp.Result {
	normal := camp.ReadResult(s.root, l, false)
	if l.SupportsRace() {
		if race := camp.ReadResult(s.root, l, true); race.At.After(normal.At) {
			return race
		}
	}
	return normal
}

func (s session) hint(l camp.Lesson, args []string) error {
	level := 1
	if len(args) > 0 {
		var err error
		level, err = strconv.Atoi(args[0])
		if len(args) != 1 || err != nil || level < 1 || level > len(l.Hints) {
			return errUsage
		}
	}
	fmt.Fprintln(s.out, camp.Hint(l, level, s.latest(l)))
	return nil
}

func (s session) ask(l camp.Lesson, args []string) error {
	client, err := tutor.FromEnv()
	if err != nil {
		return err
	}
	reply, err := client.Guide(s.ctx, s.root, l, s.latest(l), 1, strings.Join(args, " "), nil)
	if err == nil {
		fmt.Fprintln(s.out, camp.Plain(reply))
	}
	return err
}

package cli

import (
	"fmt"
	"strconv"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/i18n"
)

func revisionID(args []string) (int, error) {
	if len(args) != 1 {
		return 0, errUsage
	}
	id, err := strconv.Atoi(args[0])
	if err != nil || id < 1 {
		return 0, fmt.Errorf(i18n.Text("history.id.invalid"), errUsage)
	}
	return id, nil
}

func (s session) save(l camp.Lesson, args []string) error {
	if len(args) != 0 {
		return errUsage
	}
	r, err := camp.SaveAnswer(s.ctx, s.root, l)
	if err == nil {
		fmt.Fprintln(s.out, camp.RevisionSummary(r))
	}
	return err
}

func (s session) restore(l camp.Lesson, args []string) error {
	id, err := revisionID(args)
	if err != nil {
		return err
	}
	r, err := camp.RestoreAnswer(s.ctx, s.root, l, id)
	if err != nil {
		return err
	}
	if r.Changed {
		fmt.Fprintf(s.out, i18n.Text("cli.restore.success"), id, r.Revision.ID)
	} else {
		fmt.Fprintf(s.out, i18n.Text("cli.restore.identical"), id)
	}
	fmt.Fprintln(s.out, camp.AnswerPath(s.root, l))
	return nil
}

func (s session) history(l camp.Lesson, args []string) error {
	if len(args) == 0 {
		rows, err := camp.Revisions(s.ctx, s.root, l.ID)
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			fmt.Fprintln(s.out, i18n.Text("history.empty"))
		}
		for _, r := range rows {
			fmt.Fprintln(s.out, camp.RevisionSummary(r))
		}
		return nil
	}
	id, err := revisionID(args)
	if err != nil {
		return err
	}
	r, err := camp.GetRevision(s.ctx, s.root, l.ID, id)
	if err != nil {
		return err
	}
	fmt.Fprintln(s.out, camp.RevisionSummary(r))
	if r.Source != nil {
		fmt.Fprintln(s.out, camp.Plain(string(r.Source)))
	} else {
		fmt.Fprintln(s.out, i18n.Text("history.source.missing"))
	}
	if r.Result != nil {
		fmt.Fprintln(s.out, camp.Plain(r.Result.Output))
	}
	return nil
}

package cli

import (
	"context"
	"fmt"
	"io"
	"path/filepath"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/history"
	"concurrency.camp/internal/i18n"
	"concurrency.camp/internal/ide"
)

func configureEditor(ctx context.Context, c camp.Catalog, args []string, out io.Writer) error {
	if len(args) > 1 {
		return errUsage
	}
	var file string
	if len(c.Lessons) > 0 {
		l := c.Lessons[0]
		file = filepath.Join(l.Dir, l.AnswerFile())
	}
	editors := ide.Discover(ctx, c.Root, file)
	if len(args) == 1 {
		if _, err := editors.Save(ctx, c.Root, args[0]); err != nil {
			return err
		}
		fmt.Fprintln(out, args[0])
		return nil
	}
	saved, err := history.EditorPreference(ctx, c.Root)
	if err != nil {
		return err
	}
	if saved == "" {
		saved = "auto"
	}
	fmt.Fprintf(out, i18n.Text("config.editor.current")+"\n", camp.Plain(saved))
	for _, opt := range editors.Options {
		fmt.Fprintf(out, "%s  %s\n", camp.Plain(opt.ID), camp.Plain(opt.Name))
	}
	if len(editors.Options) == 0 {
		fmt.Fprintln(out, i18n.Text("config.editor.none"))
	}
	return nil
}

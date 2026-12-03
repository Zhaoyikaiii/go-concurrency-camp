package camp

import (
	"fmt"
	"strings"
	"unicode"

	"concurrency.camp/internal/i18n"
	"github.com/charmbracelet/x/ansi"
)

// Strip terminal control sequences from test output and provider replies.
func Plain(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' || !unicode.IsControl(r) {
			return r
		}
		return -1
	}, ansi.Strip(s))
}

func RevisionSummary(r Revision) string {
	kind := r.Kind
	switch kind {
	case "initial":
		kind = i18n.Text("history.kind.initial")
	case "save":
		kind = i18n.Text("history.kind.save")
	case "restore":
		kind = i18n.Text("history.kind.restore")
	case "before-restore":
		kind = i18n.Text("history.kind.beforeRestore")
	case "test", "blocked":
		kind = i18n.Text("history.kind.test")
	case "legacy":
		kind = i18n.Text("history.kind.legacy")
	}
	if r.Result != nil {
		if r.Result.Race {
			kind = i18n.Text("history.kind.race")
		}
		kind += " · " + Label(*r.Result)
	}
	return fmt.Sprintf("#%d  %s  %s", r.ID, r.At.Local().Format("2006-01-02 15:04:05"), kind)
}

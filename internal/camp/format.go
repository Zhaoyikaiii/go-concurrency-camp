package camp

import (
	"fmt"
	"strings"
	"unicode"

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
		kind = "初始答案"
	case "save":
		kind = "保存"
	case "restore":
		kind = "恢复"
	case "before-restore":
		kind = "恢复前的草稿"
	case "test", "blocked":
		kind = "验题"
	case "legacy":
		kind = "旧验题记录"
	}
	if r.Result != nil {
		if r.Result.Race {
			kind = "竞态"
		}
		kind += " · " + Label(*r.Result)
	}
	return fmt.Sprintf("#%d  %s  %s", r.ID, r.At.Local().Format("2006-01-02 15:04:05"), kind)
}

package camp

import (
	"fmt"

	"concurrency.camp/internal/i18n"
)

// A provider can add a diagnostic-specific suggestion to the lesson's hints.
type failureHinter interface {
	FailureHint(Result) string
}

func Hint(l Lesson, level int, r Result) string {
	hint := i18n.Text("hint.empty")
	if count := len(l.Hints); count != 0 {
		level = max(1, min(level, count))
		label := i18n.Text("hint.label")
		if count == 3 {
			label = []string{i18n.Text("hint.think"), i18n.Text("hint.experiment"), i18n.Text("hint.adjust")}[level-1]
		}
		hint = fmt.Sprintf("%s %d/%d　%s", label, level, count, l.Hints[level-1])
	}
	if provider, ok := l.backend().(failureHinter); ok && r.State == "red" {
		if evidence := provider.FailureHint(r); evidence != "" {
			return evidence + "\n" + hint
		}
	}
	return hint
}

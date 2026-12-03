package camp

import "fmt"

// A provider can add a diagnostic-specific suggestion to the lesson's hints.
type failureHinter interface {
	FailureHint(Result) string
}

func Hint(l Lesson, level int, r Result) string {
	hint := "本题尚未提供分层提示。"
	if count := len(l.Hints); count != 0 {
		level = max(1, min(level, count))
		label := "提示"
		if count == 3 {
			label = []string{"先想一想", "做个小实验", "调整方向"}[level-1]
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

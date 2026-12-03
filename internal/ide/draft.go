package ide

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"concurrency.camp/internal/i18n"
)

// Prompt renders the same text for the clipboard and the editor.
func (d Draft) Prompt() string {
	var prompt strings.Builder
	fmt.Fprintf(&prompt, i18n.Text("ide.draft.prompt"),
		promptExcerpt(d.LessonID, 80), promptExcerpt(d.Title, 180), promptExcerpt(d.Question, 1200))
	// Percent encoding can triple the UTF-8 byte count. Keep the URI below
	// the 16,000-character limit supported by the Windows SSH bridge.
	budgets := [3]int{950, 1400, 950}
	for i, m := range d.Materials {
		fmt.Fprintf(&prompt, "\n\n%s\n%s", promptExcerpt(m.Name, 80), promptExcerpt(m.Text, budgets[i]))
	}
	return prompt.String()
}

func promptExcerpt(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return strings.ToValidUTF8(s, "?")
	}
	end := maxBytes
	for end > 0 && !utf8.RuneStart(s[end]) {
		end--
	}
	return strings.ToValidUTF8(s[:end], "?") + "\n…"
}

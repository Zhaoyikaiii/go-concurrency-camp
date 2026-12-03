package tui

import (
	"strings"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/i18n"
	"github.com/charmbracelet/x/ansi"
)

type tone string

const (
	heading  tone = "1"
	accent   tone = "1;36"
	selected tone = "1;7"
	muted    tone = "2"
	link     tone = "4;36"
	good     tone = "1;32"
	bad      tone = "1;31"
	warning  tone = "1;33"
	stopped  tone = "1;35"
)

var singleLine = strings.NewReplacer("\n", " ", "\t", "    ")

// Only the view adds control sequences. Titles, paths and process output
// can come from an exercise provider or the user's editor.
func lineText(text string) string {
	return singleLine.Replace(camp.Plain(text))
}

func (m *ui) paint(style tone, text string) string {
	text = lineText(text)
	if !m.color || text == "" {
		return text
	}
	return "\x1b[" + string(style) + "m" + text + "\x1b[0m"
}

func (m *ui) columns() int { return max(1, m.width-1) }

// fit pads or clips a field by terminal cells, including wide CJK glyphs.
func fit(text string, width int) string {
	text = ansi.Truncate(text, width, "…")
	return text + strings.Repeat(" ", max(0, width-ansi.StringWidth(text)))
}

func (m *ui) rule() string {
	return m.paint(muted, strings.Repeat("─", m.columns()))
}

type indicator struct {
	symbol, label string
	style         tone
}

func outcome(state string) indicator {
	switch state {
	case "green", "pass":
		return indicator{"✓", i18n.Text("test.status.passed"), good}
	case "red", "fail":
		return indicator{"×", i18n.Text("test.status.failed"), bad}
	case "changed":
		return indicator{"↻", i18n.Text("test.status.modified"), warning}
	case "blocked":
		return indicator{"!", i18n.Text("test.status.blocked"), stopped}
	case "skip":
		return indicator{"–", i18n.Text("test.status.skipped"), muted}
	case "interrupted":
		return indicator{"!", i18n.Text("test.status.interrupted"), stopped}
	default:
		return indicator{"○", i18n.Text("test.status.unrun"), muted}
	}
}

func (m *ui) badge(state string) string {
	i := outcome(state)
	return m.paint(i.style, i.symbol+" "+i.label)
}

func (m *ui) lessonTitle() string {
	return m.paint(accent, m.lesson.ID) + m.paint(muted, "  /  ") + m.paint(heading, m.lesson.Title)
}

func (m *ui) shortcutLines(footer string) []string {
	var lines []string
	var row string
	for _, action := range strings.Split(footer, "  ") {
		key, label, _ := strings.Cut(strings.TrimSpace(action), " ")
		if key == "" {
			continue
		}
		action = m.paint(accent, key) + " " + lineText(label)
		if row != "" && ansi.StringWidth(row+"  "+action) > m.columns() {
			lines = append(lines, row)
			row = ""
		}
		if row != "" {
			row += "  "
		}
		row += action
	}
	lines = append(lines, row)
	available := max(1, m.height-lessonHeaderRows-m.visible()-2)
	return lines[:min(available, len(lines))]
}

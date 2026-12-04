package tui

import (
	"path/filepath"
	"strings"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/i18n"
	"concurrency.camp/internal/ide"
	"concurrency.camp/internal/tutor"
	"github.com/charmbracelet/x/ansi"
)

func (m *ui) visible() int { return max(1, m.height-8) }
func (m *ui) wrap(s string) []string {
	s = strings.ReplaceAll(camp.Plain(s), "\t", "    ")
	return strings.Split(ansi.Hardwrap(s, max(1, m.width-3), false), "\n")
}
func (m *ui) maxScroll() int { return max(0, len(m.body())-m.visible()) }
func (m *ui) chatStart() int {
	h := m.history[m.lesson.ID]
	if len(h) < 2 {
		return 0
	}
	lines := len(m.wrap(chatLine(h[len(h)-2]) + "\n\n" + chatLine(h[len(h)-1])))
	return min(m.maxScroll(), max(0, len(m.body())-lines))
}

type fileRow struct {
	text string
	loc  ide.Location
}

func (m *ui) lessonLocation(name string) ide.Location {
	if name == m.lesson.AnswerFile() {
		return ide.Location{Path: camp.AnswerPath(m.catalog.Root, *m.lesson)}
	}
	return ide.Location{Path: filepath.Join(m.lesson.Dir, name)}
}

func (m *ui) fileRows() []fileRow {
	var rows []fileRow
	add := func(label string, loc ide.Location) {
		path := displayLocation(loc, m.cwd)
		if loc.Path != camp.AnswerPath(m.catalog.Root, *m.lesson) {
			path = filepath.Base(loc.Path) + loc.Suffix() + i18n.Text("navigation.readOnly")
		}
		if ansi.StringWidth(label+"  "+path) >= m.width {
			rows = append(rows, fileRow{label, loc}, fileRow{path, loc})
		} else {
			rows = append(rows, fileRow{label + "  " + path, loc})
		}
	}
	switch m.tab {
	case 0:
		for _, f := range lessonFiles(*m.lesson) {
			add(f.key+" "+f.label, m.lessonLocation(f.name))
		}
	case 1:
		if m.activity == nil && m.failure.Path != "" {
			add(i18n.Text("navigation.source"), m.failure)
		}
	}
	return rows
}

const lessonHeaderRows = 3

func (m *ui) body() []string {
	var rows []string
	for _, f := range m.fileRows() {
		rows = append(rows, m.paint(link, f.text))
	}
	if len(rows) > 0 {
		rows = append(rows, "")
	}
	return append(rows, m.content()...)
}

func (m *ui) content() []string {
	switch m.tab {
	case 0:
		rows := m.wrap(m.lesson.Goal)
		rows = append(rows, "", m.paint(heading, i18n.Text("task.heading")))
		return append(rows, m.wrap(m.lesson.Contract)...)
	case 1:
		return m.testContent()
	default:
		return m.tutorContent()
	}
}

func chatLine(msg tutor.Message) string {
	who := i18n.Text("tutor.speaker.user")
	if msg.Role == "assistant" {
		who = i18n.Text("tutor.speaker.assistant")
	}
	return who + msg.Content
}

func (m *ui) tutorContent() []string {
	l := m.lesson
	var parts []string
	if n := min(m.hints[l.ID], len(l.Hints)); n > 0 {
		for i := 1; i <= n; i++ {
			r := camp.Result{}
			if i == n {
				r = m.last
			}
			parts = append(parts, camp.Hint(*l, i, r))
		}
	}
	for _, msg := range m.history[l.ID] {
		parts = append(parts, chatLine(msg))
	}
	if len(parts) == 0 {
		if len(l.Hints) > 0 {
			parts = append(parts, i18n.Text("tutor.help.hint"))
		}
		parts = append(parts, i18n.Text("tutor.help.open"))
	}
	return m.wrap(strings.Join(parts, "\n\n"))
}

func (m *ui) View() string {
	var lines []string
	var footer string
	switch {
	case m.lesson == nil:
		lines = m.catalogLines()
		footer = i18n.Text("catalog.keys")
	case m.mentor != nil:
		lines, footer = m.mentorView()
	case m.versions != nil || m.reader != nil:
		lines, footer = m.styledPanel()
	default:
		lines, footer = m.lessonLines(), i18n.Text("lesson.keys.adjacent")+m.lessonFooter()
	}
	status, footer := m.statusLine(footer)
	keys := m.shortcutLines(footer)
	for len(lines) < m.height-2-len(keys) {
		lines = append(lines, "")
	}
	lines = append(lines, m.rule(), m.paint(heading, status))
	lines = append(lines, keys...)
	for i, s := range lines {
		lines[i] = ansi.Truncate(s, m.columns(), "…")
	}
	return strings.Join(lines, "\n")
}

func (m *ui) styledPanel() ([]string, string) {
	lines, footer := m.panelView()
	lines[0], lines[1], lines[2] = m.lessonTitle(), m.paint(heading, lines[1]), m.rule()
	if h := m.versions; h != nil && m.reader == nil && len(h.rows) > 0 {
		start := h.pageStart(m.visible())
		for i := lessonHeaderRows; i < len(lines); i++ {
			if start+i-lessonHeaderRows == h.index {
				lines[i] = m.paint(selected, lines[i])
			} else {
				lines[i] = lineText(lines[i])
			}
		}
	}
	return lines, footer
}

func (m *ui) lessonLines() []string {
	tabs := []string{i18n.Text("lesson.tab.brief"), i18n.Text("lesson.tab.tests"), i18n.Text("lesson.tab.tutor")}
	tabs[m.tab] = m.paint(selected, "["+tabs[m.tab]+"]")
	bar := strings.Join(tabs, "  ")
	if remaining := m.columns() - ansi.StringWidth(bar) - 2; remaining > 0 {
		bar += "  " + m.paint(muted, strings.Repeat("─", remaining))
	}
	status := i18n.Text("lesson.status.standard") + m.modeBadge(0)
	if m.lesson.SupportsRace() {
		status += i18n.Text("lesson.status.race") + m.modeBadge(1)
	}
	lines := []string{m.lessonTitle(), status, bar}
	b := m.body()
	start := min(m.scroll, max(0, len(b)-m.visible()))
	return append(lines, b[start:min(len(b), start+m.visible())]...)
}

func (m *ui) modeBadge(index int) string {
	if a := m.activity; a != nil && a.race == (index == 1) {
		return m.paint(accent, i18n.Text("lesson.status.running"))
	}
	return m.badge(m.results[index].State)
}

func (m *ui) lessonFooter() string {
	if m.tab == 2 {
		keys := i18n.Text("lesson.keys.coaching")
		if len(m.lesson.Hints) > 0 {
			keys += i18n.Text("lesson.keys.hint")
		}
		return keys + i18n.Text("lesson.keys.next")
	}
	tests, records := i18n.Text("test.keys.run"), i18n.Text("test.keys.standard")
	if m.lesson.SupportsRace() {
		tests += i18n.Text("test.keys.race")
		records += i18n.Text("test.keys.raceResult")
	}
	if m.tab == 1 {
		return i18n.Text("test.keys.copy") + i18n.Text("test.keys.source") + tests + i18n.Text("lesson.keys.reset") + records + i18n.Text("lesson.keys.back")
	}
	hints := ""
	if len(m.lesson.Hints) > 0 {
		hints = i18n.Text("lesson.keys.hint")
	}
	return i18n.Text("lesson.keys.edit") + tests + i18n.Text("lesson.keys.actions") + hints + i18n.Text("lesson.keys.tutor")
}

func (m *ui) statusLine(footer string) (string, string) {
	switch {
	case m.busy != "":
		if m.message == i18n.Text("test.canceling") {
			return m.message, ""
		}
		return m.busy + "…", i18n.Text("navigation.cancel")
	case m.editing == "search":
		return i18n.Text("catalog.search.label") + m.input + "▏", i18n.Text("catalog.search.keys")
	case m.editing == "question":
		return i18n.Text("tutor.question.label") + m.input + "▏", i18n.Text("tutor.question.keys")
	default:
		return m.message, footer
	}
}

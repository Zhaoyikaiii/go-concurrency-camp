package tui

import (
	"path/filepath"
	"strings"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/ide"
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
	lines := len(m.wrap("你　" + h[len(h)-2].Content + "\n\n导师　" + h[len(h)-1].Content))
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
			path = filepath.Base(loc.Path) + loc.Suffix() + "（只读）"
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
			add("f 日志位置", m.failure)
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
		rows = append(rows, "", m.paint(heading, "本地任务"))
		return append(rows, m.wrap(m.lesson.Contract)...)
	case 1:
		return m.testContent()
	default:
		return m.tutorContent()
	}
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
		who := "你"
		if msg.Role == "assistant" {
			who = "导师"
		}
		parts = append(parts, who+"　"+msg.Content)
	}
	if len(parts) == 0 {
		if len(l.Hints) > 0 {
			parts = append(parts, "h　逐步查看本地提示")
		}
		parts = append(parts, "a　进入本题导师，查看或复制提示词。")
	}
	return m.wrap(strings.Join(parts, "\n\n"))
}

func (m *ui) View() string {
	var lines []string
	var footer string
	switch {
	case m.lesson == nil:
		lines = m.catalogLines()
		footer = "↑↓ 选题  Enter 打开  / 搜索  1–9 选层  0 全部  q 退出"
	case m.mentor != nil:
		lines, footer = m.mentorView()
	case m.versions != nil || m.reader != nil:
		lines, footer = m.styledPanel()
	default:
		lines, footer = m.lessonLines(), m.lessonFooter()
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
	tabs := []string{"题面", "测试", "教学"}
	tabs[m.tab] = m.paint(selected, "["+tabs[m.tab]+"]")
	bar := strings.Join(tabs, "  ")
	if remaining := m.columns() - ansi.StringWidth(bar) - 2; remaining > 0 {
		bar += "  " + m.paint(muted, strings.Repeat("─", remaining))
	}
	status := "普通 " + m.modeBadge(0)
	if m.lesson.SupportsRace() {
		status += "  竞态 " + m.modeBadge(1)
	}
	lines := []string{m.lessonTitle(), status, bar}
	b := m.body()
	start := min(m.scroll, max(0, len(b)-m.visible()))
	return append(lines, b[start:min(len(b), start+m.visible())]...)
}

func (m *ui) modeBadge(index int) string {
	if a := m.activity; a != nil && a.race == (index == 1) {
		return m.paint(accent, "● 运行中")
	}
	return m.badge(m.results[index].State)
}

func (m *ui) lessonFooter() string {
	if m.tab == 2 {
		keys := "a 导师  c 复制提示词"
		if len(m.lesson.Hints) > 0 {
			keys += "  h 提示"
		}
		return keys + "  Tab 切页  Esc 返回"
	}
	tests, records := "t 验题", "[ 普通记录"
	if m.lesson.SupportsRace() {
		tests += "  r 竞态"
		records += "  ] 竞态记录"
	}
	if m.tab == 1 {
		return "f 跳到代码  " + tests + "  i 恢复初始  " + records + "  ↑↓ 滚动  Esc 返回"
	}
	hints := ""
	if len(m.lesson.Hints) > 0 {
		hints = "  h 提示"
	}
	return "e 编辑  " + tests + "  Tab 切页  Esc 返回  s 保存  l 历史  i 恢复初始" + hints + "  a 导师"
}

func (m *ui) statusLine(footer string) (string, string) {
	switch {
	case m.busy != "":
		if m.message == "正在取消" {
			return m.message, ""
		}
		return m.busy + "…", "Esc 取消"
	case m.editing == "search":
		return "搜索　" + m.input + "▏", "Enter 确认   Esc 取消"
	case m.editing == "question":
		return "我的问题　" + m.input + "▏", "Enter 保存问题  Esc 取消"
	default:
		return m.message, footer
	}
}

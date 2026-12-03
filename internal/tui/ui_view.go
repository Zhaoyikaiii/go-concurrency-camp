package tui

import (
	"fmt"
	"path/filepath"
	"strings"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/ide"
	"github.com/charmbracelet/x/ansi"
)

func (m *ui) visible() int { return max(1, m.height-8) }
func (m *ui) wrap(s string) []string {
	return strings.Split(ansi.Hardwrap(camp.Plain(s), max(8, m.width-3), false), "\n")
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
		if m.failure.Path != "" {
			add("f 日志位置", m.failure)
		}
	}
	return rows
}

const lessonHeaderRows = 3

func (m *ui) body() []string {
	var rows []string
	for _, f := range m.fileRows() {
		rows = append(rows, f.text)
	}
	if len(rows) > 0 {
		rows = append(rows, "")
	}
	return append(rows, m.content()...)
}

func (m *ui) content() []string {
	switch m.tab {
	case 0:
		return m.wrap(m.lesson.Goal + "\n\n本地任务\n" + m.lesson.Contract)
	case 1:
		return m.testContent()
	default:
		return m.tutorContent()
	}
}

func (m *ui) testContent() []string {
	if m.last.State == "blocked" {
		return m.wrap(m.last.Output)
	}
	if m.last.At.IsZero() {
		text := "本模式还没有记录。按 t 验题。"
		if m.lesson.SupportsRace() {
			text += "按 r 运行竞态检测。"
		}
		return m.wrap(text)
	}
	var b strings.Builder
	mode := "普通测试"
	if m.last.Race {
		mode = "竞态检测"
	}
	fmt.Fprintf(&b, "%s · %s · %s\n", mode, camp.Label(m.last), m.last.At.Local().Format("01-02 15:04:05"))
	for _, c := range m.last.Cases {
		fmt.Fprintf(&b, "%s  %s\n", caseLabels[c.State], c.Name)
	}
	b.WriteString("\n" + m.last.Output)
	return m.wrap(b.String())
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
		askHelp := "a　向配置的导师发送本题任务、实现、测试和最近结果，可在本题内继续追问。"
		if !m.apiTutor {
			askHelp = "a　在 " + m.ide.Agent.Name() + " 中打开本题的提问草稿。"
		}
		if len(l.Hints) > 0 {
			parts = append(parts, "h　逐步查看本地提示")
		}
		parts = append(parts, askHelp)
	}
	return m.wrap(strings.Join(parts, "\n\n"))
}

var caseLabels = map[string]string{"pass": "通过", "fail": "失败", "skip": "跳过", "interrupted": "中断"}

var statusColors = strings.NewReplacer(
	"绿灯", "\x1b[32m绿灯\x1b[0m",
	"红灯", "\x1b[31m红灯\x1b[0m",
	"已改待测", "\x1b[33m已改待测\x1b[0m",
)

func (m *ui) View() string {
	var lines []string
	var footer string
	var endOfLinks int
	switch {
	case m.lesson == nil:
		lines = m.catalogLines()
		footer = "↑↓ 选题  Enter 打开  / 搜索  数字选层  0 全部  q 退出"
	case m.versions != nil || m.reader != nil:
		lines, footer = m.panelView()
	default:
		lines, footer, endOfLinks = m.lessonLines()
	}
	for len(lines) < m.height-3 {
		lines = append(lines, "")
	}
	status, footer := m.statusLine(footer)
	lines = append(lines, status, footer)
	for i, s := range lines {
		lines[i] = ansi.Truncate(camp.Plain(s), max(8, m.width-1), "…")
		if m.color {
			lines[i] = statusColors.Replace(lines[i])
			if i >= lessonHeaderRows && i < endOfLinks {
				lines[i] = "\x1b[4m" + lines[i] + "\x1b[0m"
			}
		}
	}
	return strings.Join(lines, "\n")
}

func (m *ui) catalogLines() []string {
	group := "全部层级"
	if m.level != 0 {
		group = fmt.Sprintf("L%d", m.level)
	}
	lines := []string{"练习题库", fmt.Sprintf("%s   %d 道题   搜索 %s", group, len(m.rows), m.query), ""}
	start := m.index / m.visible() * m.visible()
	if len(m.rows) == 0 {
		lines = append(lines, "没有匹配的题目。Esc 清除筛选。")
	}
	for i := start; i < min(len(m.rows), start+m.visible()); i++ {
		mark := "  "
		if i == m.index {
			mark = "▸ "
		}
		l := m.rows[i]
		line := mark + l.ID + "   " + l.Title
		if state := m.progress[l.ID]; state != "" {
			line += "   " + state
		}
		lines = append(lines, line)
	}
	return lines
}

func (m *ui) lessonLines() ([]string, string, int) {
	l := m.lesson
	tabs := []string{"题面", "测试", "教学"}
	tabs[m.tab] = "[" + tabs[m.tab] + "]"
	status := "普通 " + camp.Label(m.results[0])
	if l.SupportsRace() {
		status += "   竞态 " + camp.Label(m.results[1])
	}
	lines := []string{l.ID + "   " + l.Title, status + "     " + strings.Join(tabs, "  "), ""}
	b := m.body()
	start := min(m.scroll, max(0, len(b)-m.visible()))
	endOfLinks := len(lines) + min(m.visible(), max(0, len(m.fileRows())-start))
	lines = append(lines, b[start:min(len(b), start+m.visible())]...)
	return lines, m.lessonFooter(), endOfLinks
}

func (m *ui) lessonFooter() string {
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
	return "e 编辑  s 保存  l 历史  i 恢复初始  " + tests + hints + "  a 导师  Tab 切页"
}

func (m *ui) statusLine(footer string) (string, string) {
	switch {
	case m.busy != "":
		return m.busy + "…   Esc 取消", footer
	case m.editing == "search":
		return "搜索　" + m.input + "▏", "Enter 确认   Esc 取消"
	case m.editing == "ask" && !m.apiTutor:
		return "向 " + m.ide.Agent.Name() + " 提问　" + m.input + "▏", "Enter 打开提问草稿   Esc 取消"
	case m.editing == "ask":
		return "向导师提问　" + m.input + "▏", "Enter 确认   Esc 取消"
	default:
		return m.message, footer
	}
}

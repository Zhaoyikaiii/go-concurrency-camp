package camp

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

type runDone struct {
	result Result
	err    error
}
type replyDone struct {
	question, answer string
	err              error
}
type editDone struct {
	id  string
	err error
}

type ui struct {
	ctx                                      context.Context
	catalog                                  Catalog
	cwd                                      string
	rows                                     []Lesson
	lesson                                   *Lesson
	color                                    bool
	width, height, index, scroll, level, tab int
	query, input, editing, message, busy     string
	cancel                                   context.CancelFunc
	hints                                    map[string]int
	history                                  map[string][]chatMessage
	progress                                 map[string]string
	results                                  [2]Result
	last                                     Result
	failure                                  fileLocation
	zedSSH                                   bool
}

func newUI(ctx context.Context, c Catalog, cwd string) *ui {
	m := &ui{ctx: ctx, catalog: c, cwd: cwd, rows: c.Lessons, width: 80, height: 24, hints: map[string]int{}, history: map[string][]chatMessage{}, progress: map[string]string{}}
	m.zedSSH = useZedSSH()
	_, noColor := os.LookupEnv("NO_COLOR")
	m.color = !noColor && os.Getenv("TERM") != "dumb"
	for _, l := range c.Lessons {
		m.mark(l.ID, ReadResult(c.Root, l, false), ReadResult(c.Root, l, true))
	}
	return m
}
func (m *ui) mark(id string, normal, race Result) {
	var parts []string
	if !normal.At.IsZero() {
		parts = append(parts, "普通 "+label(normal))
	}
	if !race.At.IsZero() {
		parts = append(parts, "竞态 "+label(race))
	}
	m.progress[id] = strings.Join(parts, " · ")
}
func (m *ui) Init() tea.Cmd {
	if m.lesson != nil {
		return tea.EnableMouseCellMotion
	}
	return nil
}
func (m *ui) open(l Lesson) {
	m.lesson = &l
	m.tab = 0
	m.scroll = 0
	m.message = ""
	m.refresh()
}
func (m *ui) refresh() {
	m.results = [2]Result{ReadResult(m.catalog.Root, *m.lesson, false), ReadResult(m.catalog.Root, *m.lesson, true)}
	m.mark(m.lesson.ID, m.results[0], m.results[1])
	last := m.results[0]
	if m.results[1].At.After(last.At) {
		last = m.results[1]
	}
	m.selectResult(last)
}
func (m *ui) selectResult(r Result) {
	m.last = r
	m.failure = fileLocation{}
	if r.State == "red" || r.State == "changed" {
		m.failure = firstLessonLocation(*m.lesson, r.Output)
	}
}
func (m *ui) filter() {
	m.rows = nil
	for _, l := range m.catalog.Filter(m.query) {
		if m.level == 0 || int(l.ID[1]-'0') == m.level {
			m.rows = append(m.rows, l)
		}
	}
	m.index = 0
}
func (m *ui) run(race bool) tea.Cmd {
	ctx, cancel := context.WithCancel(m.ctx)
	m.cancel = cancel
	m.busy = "正在运行 go test"
	if race {
		m.busy += " -race"
	}
	m.tab = 1
	m.scroll = 0
	m.message = ""
	l := *m.lesson
	root := m.catalog.Root
	return func() tea.Msg { defer cancel(); r, err := Run(ctx, root, l, race); return runDone{r, err} }
}
func (m *ui) ask(question string) tea.Cmd {
	tutor, err := TutorFromEnv()
	if err != nil {
		m.message = err.Error()
		return nil
	}
	if strings.TrimSpace(question) == "" {
		question = "根据现在的测试，给我一个下一步可以验证的问题。"
	}
	m.refresh()
	ctx, cancel := context.WithCancel(m.ctx)
	m.cancel = cancel
	m.busy = "导师正在回答"
	l, last, level := *m.lesson, m.last, max(1, m.hints[m.lesson.ID])
	history := append([]chatMessage(nil), m.history[l.ID]...)
	return func() tea.Msg {
		defer cancel()
		a, e := tutor.Guide(ctx, l, last, level, question, history)
		return replyDone{question, a, e}
	}
}
func (m *ui) openLocation(loc fileLocation) tea.Cmd {
	if loc.path == "" {
		m.message = "当前测试记录没有可跳转的本题行号"
		return nil
	}
	if m.zedSSH {
		if err := sendZedOpen(m.catalog.Root, loc); err != nil {
			m.message = err.Error()
		} else {
			m.message = "已向本机 Zed 发送打开请求  " + loc.display(m.cwd)
		}
		return nil
	}
	cmd, err := editor(loc)
	if err != nil {
		m.message = err.Error()
		return nil
	}
	id := m.lesson.ID
	return tea.ExecProcess(cmd, func(e error) tea.Msg { return editDone{id, e} })
}
func (m *ui) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = max(12, v.Width)
		m.height = max(8, v.Height)
		return m, nil
	case runDone:
		m.busy = ""
		m.cancel = nil
		m.refresh()
		if v.err != nil {
			m.message = v.err.Error()
		} else {
			m.selectResult(v.result)
			m.message = "测试完成 · " + label(v.result)
		}
		return m, nil
	case replyDone:
		m.busy = ""
		m.cancel = nil
		if v.err != nil {
			m.message = v.err.Error()
			return m, nil
		}
		id := m.lesson.ID
		h := append(m.history[id], chatMessage{"user", v.question}, chatMessage{"assistant", v.answer})
		m.history[id] = h[max(0, len(h)-12):]
		m.scroll = m.chatStart()
		m.message = "可按 a 继续追问"
		return m, nil
	case editDone:
		if m.lesson == nil {
			return m, nil
		}
		if m.lesson.ID != v.id {
			return m, tea.EnableMouseCellMotion
		}
		m.refresh()
		if v.err != nil {
			m.message = v.err.Error()
		} else {
			m.message = "已打开文件，保存后按 t 验题"
		}
		// ExecProcess releases the terminal and resets mouse reporting.
		return m, tea.EnableMouseCellMotion
	case tea.MouseMsg:
		return m, m.mouse(v)
	case tea.KeyMsg:
		key := v.String()
		if key == "ctrl+c" {
			if m.cancel != nil {
				m.cancel()
			}
			return m, tea.Quit
		}
		if m.busy != "" {
			if key == "esc" && m.cancel != nil {
				m.cancel()
				m.message = "正在取消"
			}
			return m, nil
		}
		if m.editing != "" {
			return m, m.inputKey(v)
		}
		if key == "q" {
			return m, tea.Quit
		}
		if m.lesson == nil {
			return m, m.listKey(key)
		}
		switch key {
		case "esc", "b":
			m.refresh()
			m.lesson = nil
			m.message = ""
			m.scroll = 0
			return m, tea.DisableMouse
		case "tab", "right":
			m.tab = (m.tab + 1) % 3
			m.scroll = 0
		case "left":
			m.tab = (m.tab + 2) % 3
			m.scroll = 0
		case "up", "k":
			m.scroll = max(0, m.scroll-1)
		case "down", "j":
			m.scroll = min(m.maxScroll(), m.scroll+1)
		case "pgdown":
			m.scroll = min(m.maxScroll(), m.scroll+m.visible())
		case "pgup":
			m.scroll = max(0, m.scroll-m.visible())
		case "home":
			m.scroll = 0
		case "end":
			m.scroll = m.maxScroll()
		case "t", "r":
			return m, m.run(key == "r")
		case "[", "]":
			m.refresh()
			m.tab, m.scroll = 1, 0
			if key == "]" {
				m.selectResult(m.results[1])
			} else {
				m.selectResult(m.results[0])
			}
			m.message = ""
		case "h":
			m.refresh()
			m.tab = 2
			m.scroll = 0
			id := m.lesson.ID
			m.hints[id] = min(3, m.hints[id]+1)
			m.message = fmt.Sprintf("离线提示 %d/3", m.hints[id])
		case "a":
			if _, e := TutorFromEnv(); e != nil {
				m.message = e.Error()
				return m, nil
			}
			m.tab = 2
			m.editing = "ask"
			m.input = ""
			m.message = ""
		case "f":
			return m, m.openLocation(m.failure)
		default:
			for _, f := range lessonFiles {
				if key == f.key {
					return m, m.openLocation(fileLocation{path: filepath.Join(m.lesson.Dir, f.name)})
				}
			}
		}
	}
	return m, nil
}
func (m *ui) inputKey(k tea.KeyMsg) tea.Cmd {
	switch k.String() {
	case "esc":
		m.editing = ""
		m.input = ""
	case "enter":
		mode, value := m.editing, m.input
		m.editing = ""
		m.input = ""
		if mode == "search" {
			m.query = value
			m.filter()
		} else {
			return m.ask(value)
		}
	case "backspace", "ctrl+h":
		rr := []rune(m.input)
		if len(rr) > 0 {
			m.input = string(rr[:len(rr)-1])
		}
	case "ctrl+u":
		m.input = ""
	default:
		if k.Type == tea.KeyRunes || k.Type == tea.KeySpace {
			v := string(k.Runes)
			if k.Type == tea.KeySpace {
				v = " "
			}
			r := []rune(m.input + plain(v))
			m.input = string(r[:min(len(r), 300)])
		}
	}
	return nil
}
func (m *ui) listKey(k string) tea.Cmd {
	switch k {
	case "/":
		m.editing = "search"
		m.input = m.query
	case "esc":
		m.query = ""
		m.level = 0
		m.filter()
	case "up", "k":
		m.index = max(0, m.index-1)
	case "down", "j":
		m.index = max(0, min(len(m.rows)-1, m.index+1))
	case "pgup":
		m.index = max(0, m.index-m.visible())
	case "pgdown":
		m.index = max(0, min(len(m.rows)-1, m.index+m.visible()))
	case "home":
		m.index = 0
	case "end":
		m.index = max(0, len(m.rows)-1)
	case "enter":
		if len(m.rows) > 0 {
			m.open(m.rows[m.index])
			return tea.EnableMouseCellMotion
		}
	default:
		if len(k) == 1 && k[0] >= '0' && k[0] <= '7' {
			m.level = int(k[0] - '0')
			m.filter()
		}
	}
	return nil
}

// Strip terminal control sequences from test output and provider replies.
func plain(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' || !unicode.IsControl(r) {
			return r
		}
		return -1
	}, ansi.Strip(s))
}
func (m *ui) visible() int { return max(1, m.height-8) }
func (m *ui) wrap(s string) []string {
	return strings.Split(ansi.Hardwrap(plain(s), max(8, m.width-3), false), "\n")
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
	loc  fileLocation
}

func (m *ui) fileRows() []fileRow {
	var rows []fileRow
	add := func(label string, loc fileLocation) {
		path := loc.display(m.cwd)
		if ansi.StringWidth(label+"  "+path) >= m.width {
			rows = append(rows, fileRow{label, loc}, fileRow{path, loc})
		} else {
			rows = append(rows, fileRow{label + "  " + path, loc})
		}
	}
	switch m.tab {
	case 0:
		for _, f := range lessonFiles {
			add(f.key+" "+f.label, fileLocation{path: filepath.Join(m.lesson.Dir, f.name)})
		}
	case 1:
		if m.failure.path != "" {
			add("f 日志位置", m.failure)
		}
	}
	return rows
}

const lessonHeaderRows = 3

func (m *ui) mouse(v tea.MouseMsg) tea.Cmd {
	if m.lesson == nil || m.busy != "" || m.editing != "" || v.Action != tea.MouseActionPress {
		return nil
	}
	switch v.Button {
	case tea.MouseButtonWheelUp:
		m.scroll = max(0, m.scroll-3)
	case tea.MouseButtonWheelDown:
		m.scroll = min(m.maxScroll(), m.scroll+3)
	case tea.MouseButtonLeft:
		y := v.Y - lessonHeaderRows
		if y < 0 || y >= m.visible() || v.Alt || v.Ctrl || v.Shift {
			return nil
		}
		i := y + min(m.scroll, m.maxScroll())
		rows := m.fileRows()
		if i < len(rows) && v.X >= 0 && v.X < min(m.width-1, ansi.StringWidth(rows[i].text)) {
			return m.openLocation(rows[i].loc)
		}
	}
	return nil
}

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
	l := m.lesson
	switch m.tab {
	case 0:
		return m.wrap(l.Goal + "\n\n本地任务\n" + l.Contract)
	case 1:
		if m.last.At.IsZero() {
			return m.wrap("本模式还没有记录。按 t 运行普通测试，按 r 运行竞态检测。")
		}
		var b strings.Builder
		mode := "普通测试"
		if m.last.Race {
			mode = "竞态检测"
		}
		fmt.Fprintf(&b, "%s · %s · %s\n", mode, label(m.last), m.last.At.Local().Format("01-02 15:04:05"))
		for _, c := range m.last.Cases {
			fmt.Fprintf(&b, "%s  %s\n", caseLabels[c.State], c.Name)
		}
		b.WriteString("\n" + m.last.Output)
		return m.wrap(b.String())
	default:
		var parts []string
		if n := m.hints[l.ID]; n > 0 {
			for i := 1; i <= n; i++ {
				r := Result{}
				if i == n {
					r = m.last
				}
				parts = append(parts, Hint(*l, i, r))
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
			parts = []string{"h　逐步查看本地提示", "a　向配置的导师发送本题任务、实现、测试和最近结果，可在本题内继续追问。"}
		}
		return m.wrap(strings.Join(parts, "\n\n"))
	}
}

var caseLabels = map[string]string{"pass": "通过", "fail": "失败", "skip": "跳过", "interrupted": "中断"}

var statusColors = strings.NewReplacer(
	"绿灯", "\x1b[32m绿灯\x1b[0m",
	"红灯", "\x1b[31m红灯\x1b[0m",
	"已改待测", "\x1b[33m已改待测\x1b[0m",
)

func (m *ui) View() string {
	var lines []string
	var endOfLinks int
	footer := "↑↓ 选题  Enter 打开  / 搜索  1–7 分层  0 全部  q 退出"
	if m.lesson == nil {
		group := "全部层级"
		if m.level != 0 {
			group = fmt.Sprintf("L%d", m.level)
		}
		lines = append(lines, "Go 并发训练营", fmt.Sprintf("%s   %d 道题   搜索 %s", group, len(m.rows), m.query), "")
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
	} else {
		l := m.lesson
		tabs := []string{"题面", "测试", "教学"}
		tabs[m.tab] = "[" + tabs[m.tab] + "]"
		lines = append(lines, l.ID+"   "+l.Title, "普通 "+label(m.results[0])+"   竞态 "+label(m.results[1])+"     "+strings.Join(tabs, "  "), "")
		b := m.body()
		start := min(m.scroll, max(0, len(b)-m.visible()))
		endOfLinks = len(lines) + min(m.visible(), max(0, len(m.fileRows())-start))
		lines = append(lines, b[start:min(len(b), start+m.visible())]...)
		footer = "单击文件或按 e 编辑  t 验题  r 竞态  h 提示  a 导师  Tab 切页  Esc 返回"
		if m.tab == 1 {
			footer = "f 跳到代码  t 验题  r 竞态  [ 普通记录  ] 竞态记录  ↑↓ 滚动  Esc 返回"
		}
		if m.zedSSH && m.tab == 0 {
			footer = "e 本机 Zed 打开  Ctrl+单击路径  t 验题  r 竞态  h 提示  a 导师  Esc 返回"
		}
	}
	for len(lines) < m.height-3 {
		lines = append(lines, "")
	}
	status := m.message
	if m.busy != "" {
		status = m.busy + "…   Esc 取消"
	}
	if m.editing != "" {
		status = "搜索　" + m.input + "▏"
		if m.editing == "ask" {
			status = "向导师提问　" + m.input + "▏"
		}
		footer = "Enter 确认   Esc 取消"
	}
	lines = append(lines, status, footer)
	for i, s := range lines {
		lines[i] = ansi.Truncate(plain(s), max(8, m.width-1), "…")
		if m.color {
			lines[i] = statusColors.Replace(lines[i])
			if i >= lessonHeaderRows && i < endOfLinks {
				lines[i] = "\x1b[4m" + lines[i] + "\x1b[0m"
			}
		}
	}
	return strings.Join(lines, "\n")
}

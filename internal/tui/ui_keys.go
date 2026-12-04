package tui

import (
	"fmt"
	"slices"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/i18n"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func (m *ui) key(k tea.KeyMsg) tea.Cmd {
	key := k.String()
	if key == "ctrl+c" {
		if m.cancel != nil {
			m.cancel()
		}
		return tea.Quit
	}
	if m.busy != "" {
		if key == "esc" && m.cancel != nil {
			m.cancel()
			m.message = i18n.Text("test.canceling")
		}
		return nil
	}
	if m.editing != "" {
		return m.inputKey(k)
	}
	if key == "q" {
		return tea.Quit
	}
	if m.lesson == nil {
		return m.listKey(key)
	}
	if m.mentor != nil {
		return m.mentorKey(key)
	}
	if m.versions != nil || m.reader != nil {
		return m.panelKey(key)
	}
	return m.lessonKey(key)
}

func (m *ui) lessonKey(key string) tea.Cmd {
	if (key == "r" || key == "]") && !m.lesson.SupportsRace() {
		m.message = i18n.Text("test.race.onlyStandard")
		return nil
	}
	switch key {
	case "esc", "b":
		m.refresh()
		m.lesson = nil
		m.message = ""
		m.leaveMentorLesson()
		m.scroll = 0
		return tea.DisableMouse
	case "tab", "right":
		m.tab, m.scroll = (m.tab+1)%3, 0
	case "left":
		m.tab, m.scroll = (m.tab+2)%3, 0
	case "n":
		m.moveLesson(1)
	case "N":
		m.moveLesson(-1)
	case "up", "down", "k", "j", "pgup", "pgdown", "home", "end":
		m.scroll = moveInPanel(key, m.scroll, m.maxScroll(), m.visible())
	case "t", "r":
		return m.run(key == "r")
	case "s":
		m.checkpoint()
	case "l", "H":
		m.openAnswerHistory()
	case "i", "I":
		m.restoreInitialAnswer()
	case "[", "]":
		m.showTestResult(key == "]")
	case "h":
		m.nextHint()
	case "a":
		m.openMentor()
	case "c":
		if m.tab == 1 {
			return m.copyTestContext()
		}
		if m.tab == 2 && m.openMentor() {
			return m.copyMentorPrompt()
		}
	case "f":
		return m.openLocation(m.failure)
	default:
		for _, f := range lessonFiles(*m.lesson) {
			if key == f.key {
				return m.openLocation(m.lessonLocation(f.name))
			}
		}
	}
	return nil
}

func (m *ui) moveLesson(step int) {
	next := m.index + step
	switch {
	case next < 0:
		m.message = i18n.Text("lesson.navigation.first")
	case next >= len(m.rows):
		m.message = i18n.Text("lesson.navigation.last")
	default:
		m.open(m.rows[next])
	}
}

func (m *ui) showTestResult(race bool) {
	m.refresh()
	m.tab, m.scroll = 1, 0
	m.selectMode(race)
	m.message = ""
}

func (m *ui) selectMode(race bool) {
	result := m.results[0]
	if race {
		result = m.results[1]
	}
	result.Race = race
	m.selectResult(result)
}

func (m *ui) nextHint() {
	m.tab, m.scroll = 2, 0
	count := len(m.lesson.Hints)
	if count == 0 {
		m.message = i18n.Text("hint.offline.unavailable")
		return
	}
	m.refresh()
	id := m.lesson.ID
	m.hints[id] = min(count, m.hints[id]+1)
	m.message = fmt.Sprintf(i18n.Text("hint.offline.level"), m.hints[id], count)
	if m.link != nil && m.link.current.ID != 0 {
		if err := m.link.store.SetHint(m.ctx, m.link.current.ID, m.hints[id]); err != nil {
			m.message = err.Error()
		}
	}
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
		} else if mode == "question" {
			m.setMentorQuestion(value)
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
			r := []rune(m.input + camp.Plain(v))
			m.input = string(r[:min(len(r), 300)])
		}
	}
	return nil
}
func (m *ui) listKey(k string) tea.Cmd {
	switch k {
	case "L":
		m.switchLanguage()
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
	case "c":
		return m.continueLesson()
	default:
		if len(k) == 1 && k[0] >= '0' && k[0] <= '9' {
			m.level = int(k[0] - '0')
			m.filter()
		}
	}
	return nil
}

func (m *ui) continueLesson() tea.Cmd {
	id := m.lastLessonID
	if id == "" && m.link != nil {
		var err error
		id, err = m.link.store.LastLessonID(m.ctx)
		if err != nil {
			m.message = err.Error()
			return nil
		}
	}
	if id == "" {
		m.message = i18n.Text("catalog.continue.empty")
		return nil
	}
	lesson, err := m.catalog.Find(id)
	if err != nil {
		m.message = err.Error()
		return nil
	}
	if !slices.ContainsFunc(m.rows, func(row camp.Lesson) bool { return row.ID == lesson.ID }) {
		m.query, m.level = "", 0
		m.filter()
	}
	m.open(lesson)
	return tea.EnableMouseCellMotion
}

func (m *ui) mouse(v tea.MouseMsg) tea.Cmd {
	if m.lesson == nil || m.busy != "" || m.editing != "" || v.Action != tea.MouseActionPress {
		return nil
	}
	if m.mentor != nil {
		switch v.Button {
		case tea.MouseButtonWheelUp:
			return m.mentorKey("up")
		case tea.MouseButtonWheelDown:
			return m.mentorKey("down")
		}
		return nil
	}
	if m.versions != nil || m.reader != nil {
		switch v.Button {
		case tea.MouseButtonWheelUp:
			return m.panelKey("up")
		case tea.MouseButtonWheelDown:
			return m.panelKey("down")
		case tea.MouseButtonLeft:
			if !v.Alt && !v.Ctrl && !v.Shift {
				m.selectHistoryRow(v.X, v.Y)
			}
		}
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

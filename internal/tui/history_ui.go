package tui

import (
	"fmt"
	"path/filepath"
	"strings"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/ide"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

type lessonReader struct {
	title, text string
	scroll      int
}

type answerHistory struct {
	rows    []camp.Revision
	index   int
	confirm historyConfirmation
}

type historyConfirmation struct {
	id   int
	verb string
}

const restoreVersion = "恢复"
const deleteVersion = "删除"

func (h *answerHistory) pageStart(pageSize int) int { return h.index / pageSize * pageSize }

func (h *answerHistory) rowText(i int) string {
	marker := "  "
	if i == h.index {
		marker = "▸ "
	}
	return marker + camp.RevisionSummary(h.rows[i])
}

func (m *ui) selectHistoryRow(x, y int) {
	h := m.versions
	offset := y - lessonHeaderRows
	if h == nil || h.confirm.id != 0 || m.reader != nil || offset < 0 || offset >= m.visible() {
		return
	}
	i := h.pageStart(m.visible()) + offset
	if i < len(h.rows) && x >= 0 && x < min(m.width-1, ansi.StringWidth(h.rowText(i))) {
		h.index = i
		m.message = ""
	}
}

func (m *ui) readLessonFile(loc ide.Location) {
	name := filepath.Base(loc.Path)
	data, err := m.lesson.VerifyReference(name)
	if err != nil {
		m.message = err.Error()
		return
	}
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	r := &lessonReader{title: name + loc.Suffix(), text: text}
	if loc.Line > 1 {
		lines := strings.Split(text, "\n")
		before := strings.Join(lines[:min(loc.Line-1, len(lines))], "\n")
		r.scroll = len(m.wrap(before))
	}
	m.reader = r
}

func (m *ui) openAnswerHistory() {
	rows, err := camp.Revisions(m.ctx, m.catalog.Root, m.lesson.ID)
	if err != nil {
		m.message = err.Error()
		return
	}
	m.versions = &answerHistory{rows: rows}
	m.reader = nil
	m.message = ""
}

func (m *ui) previewRevision(id int) {
	r, err := camp.GetRevision(m.ctx, m.catalog.Root, m.lesson.ID, id)
	if err != nil {
		m.message = err.Error()
		return
	}
	body := string(r.Source)
	if r.Source == nil {
		body = "这条记录没有保存答案源码。"
	}
	if r.Result != nil {
		body += "\n\n验题输出\n" + r.Result.Output
	}
	m.reader = &lessonReader{title: camp.RevisionSummary(r), text: body}
	m.message = ""
}

func moveInPanel(key string, index, last, page int) int {
	switch key {
	case "up", "k":
		index--
	case "down", "j":
		index++
	case "pgup":
		index -= page
	case "pgdown":
		index += page
	case "home":
		index = 0
	case "end":
		index = last
	}
	return max(0, min(index, last))
}

func (m *ui) panelKey(key string) tea.Cmd {
	h := m.versions
	if h != nil && h.confirm.id != 0 {
		m.confirmHistoryAction(key)
		return nil
	}
	if key == "esc" || key == "b" {
		if m.reader != nil {
			m.reader = nil
		} else {
			m.versions = nil
		}
		m.message = ""
		return nil
	}
	if key == "e" && h != nil {
		return m.openLocation(m.lessonLocation(m.lesson.AnswerFile()))
	}
	if h != nil && len(h.rows) > 0 && (key == "R" || key == "D") {
		h.confirm = historyConfirmation{id: h.rows[h.index].ID, verb: restoreVersion}
		m.message = "请先保存 IDE 中未写入磁盘的编辑"
		if key == "D" {
			h.confirm.verb = deleteVersion
			m.message = "此版本的源码和验题记录将一同删除"
		}
		return nil
	}
	if m.reader != nil {
		last := max(0, len(m.wrap(m.reader.text))-m.visible())
		m.reader.scroll = moveInPanel(key, min(m.reader.scroll, last), last, m.visible())
		return nil
	}
	if key == "enter" && len(h.rows) > 0 {
		m.previewRevision(h.rows[h.index].ID)
		return nil
	}
	h.index = moveInPanel(key, h.index, len(h.rows)-1, m.visible())
	return nil
}

func (m *ui) panelView() ([]string, string) {
	h := m.versions
	lines := []string{m.lesson.ID + "   " + m.lesson.Title}
	footer := "↑↓ 滚动  Esc 返回"
	if r := m.reader; r != nil {
		lines = append(lines, r.title+"（只读）", "")
		body := m.wrap(r.text)
		start := min(r.scroll, max(0, len(body)-m.visible()))
		lines = append(lines, body[start:min(len(body), start+m.visible())]...)
		if h != nil {
			footer = "R 恢复  D 删除  e 打开工作文件  ↑↓ 滚动  Esc 返回历史"
		}
	} else {
		lines = append(lines, "答题历史", "")
		if len(h.rows) == 0 {
			lines = append(lines, m.wrap("还没有答题记录。返回后按 s 保存答案，或按 t 验题。")...)
		} else {
			start := h.pageStart(m.visible())
			for i := start; i < min(len(h.rows), start+m.visible()); i++ {
				lines = append(lines, h.rowText(i))
			}
			footer = "R 恢复  D 删除  e 打开工作文件  Enter 查看  ↑↓/单击选版本  Esc 返回"
		}
	}
	if h != nil && h.confirm.id != 0 {
		footer = fmt.Sprintf("%s #%d？ y 确认  n/Esc 取消", h.confirm.verb, h.confirm.id)
	}
	return lines, footer
}

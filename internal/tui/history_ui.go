package tui

import (
	"fmt"
	"path/filepath"
	"strings"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/ide"
)

type lessonReader struct {
	title, text string
	scroll      int
}

type answerHistory struct {
	rows      []camp.Revision
	index     int
	confirmID int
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

func (m *ui) panelKey(key string) {
	h := m.versions
	if h != nil && h.confirmID != 0 {
		m.confirmRestore(key)
		return
	}
	if key == "esc" || key == "b" {
		if m.reader != nil {
			m.reader = nil
		} else {
			m.versions = nil
		}
		m.message = ""
		return
	}
	if key == "R" && h != nil && len(h.rows) > 0 {
		h.confirmID = h.rows[h.index].ID
		m.message = ""
		return
	}
	if m.reader != nil {
		last := max(0, len(m.wrap(m.reader.text))-m.visible())
		m.reader.scroll = moveInPanel(key, min(m.reader.scroll, last), last, m.visible())
		return
	}
	if key == "enter" && len(h.rows) > 0 {
		m.previewRevision(h.rows[h.index].ID)
		return
	}
	h.index = moveInPanel(key, h.index, len(h.rows)-1, m.visible())
}

func (m *ui) confirmRestore(key string) {
	switch key {
	case "n", "esc", "b":
		m.versions.confirmID = 0
		m.message = "已取消恢复"
	case "y":
		id := m.versions.confirmID
		m.versions.confirmID = 0
		r, err := camp.RestoreAnswer(m.ctx, m.catalog.Root, *m.lesson, id)
		if err != nil {
			m.message = err.Error()
			return
		}
		m.refresh()
		m.openAnswerHistory()
		if m.message == "" {
			m.message = fmt.Sprintf("已从 #%d 恢复答案，当前版本 #%d", id, r.ID)
		}
	}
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
			footer = "↑↓ 滚动  R 恢复此版本  Esc 返回历史"
		}
	} else {
		lines = append(lines, "答题历史", "")
		if len(h.rows) == 0 {
			lines = append(lines, m.wrap("还没有答题记录。返回后按 s 保存答案，或按 t 验题。")...)
		} else {
			start := h.index / m.visible() * m.visible()
			for i := start; i < min(len(h.rows), start+m.visible()); i++ {
				marker := "  "
				if i == h.index {
					marker = "▸ "
				}
				lines = append(lines, marker+camp.RevisionSummary(h.rows[i]))
			}
			footer = "↑↓ 选版本  Enter 查看  R 恢复  Esc 返回"
		}
	}
	if h != nil && h.confirmID != 0 {
		footer = fmt.Sprintf("恢复 #%d？ y 确认  n/Esc 取消", h.confirmID)
	}
	return lines, footer
}

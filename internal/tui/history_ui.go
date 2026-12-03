package tui

import (
	"path/filepath"
	"strings"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/i18n"
	"concurrency.camp/internal/ide"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

type lessonReader struct {
	title, text string
	scroll      int
}

type answerHistory struct {
	rows  []camp.Revision
	index int
}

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
	if h == nil || m.reader != nil || offset < 0 || offset >= m.visible() {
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
		body = i18n.Text("history.preview.noSource")
	}
	if r.Result != nil {
		body += i18n.Text("history.preview.output") + r.Result.Output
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
	selected := h != nil && len(h.rows) > 0
	switch {
	case key == "esc" || key == "b":
		if m.reader != nil {
			m.reader = nil
		} else {
			m.versions = nil
		}
		m.message = ""
	case key == "e" && h != nil:
		return m.openLocation(m.lessonLocation(m.lesson.AnswerFile()))
	case strings.EqualFold(key, "i") && h != nil:
		m.restoreInitialAnswer()
	case strings.EqualFold(key, "r") && selected:
		m.restoreHistoryVersion(h.rows[h.index].ID)
	case strings.EqualFold(key, "d") && selected:
		m.deleteHistoryVersion(h.rows[h.index].ID)
	case m.reader != nil:
		last := max(0, len(m.wrap(m.reader.text))-m.visible())
		m.reader.scroll = moveInPanel(key, min(m.reader.scroll, last), last, m.visible())
	case key == "enter" && selected:
		m.previewRevision(h.rows[h.index].ID)
	default:
		h.index = moveInPanel(key, h.index, len(h.rows)-1, m.visible())
	}
	return nil
}

func (m *ui) panelView() ([]string, string) {
	h := m.versions
	lines := []string{m.lesson.ID + "   " + m.lesson.Title}
	footer := i18n.Text("navigation.scrollBack")
	if r := m.reader; r != nil {
		lines = append(lines, r.title+i18n.Text("navigation.readOnly"), "")
		body := m.wrap(r.text)
		start := min(r.scroll, max(0, len(body)-m.visible()))
		lines = append(lines, body[start:min(len(body), start+m.visible())]...)
		if h != nil {
			footer = i18n.Text("history.preview.keys")
		}
	} else {
		lines = append(lines, i18n.Text("history.title"), "")
		if len(h.rows) == 0 {
			lines = append(lines, m.wrap(i18n.Text("history.emptyHelp"))...)
			footer = i18n.Text("history.emptyKeys")
		} else {
			start := h.pageStart(m.visible())
			for i := start; i < min(len(h.rows), start+m.visible()); i++ {
				lines = append(lines, h.rowText(i))
			}
			footer = i18n.Text("history.list.keys")
		}
	}
	return lines, footer
}

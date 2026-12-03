package tui

import (
	"fmt"
	"slices"
	"strings"

	"concurrency.camp/internal/camp"
	"github.com/charmbracelet/x/ansi"
)

type catalogColumns struct {
	title, status int
	race          bool
}

func (m *ui) catalogColumns() catalogColumns {
	race := slices.ContainsFunc(m.rows, func(l camp.Lesson) bool { return l.SupportsRace() })
	n := 1
	if race {
		n++
	}
	status := 12 // room for the longest Chinese status and its symbol
	if m.columns() < 52 {
		status = 3
	}
	return catalogColumns{title: max(1, m.columns()-n*status), status: status, race: race}
}

func (m *ui) catalogLines() []string {
	group := "全部层级"
	if m.level != 0 {
		group = fmt.Sprintf("L%d", m.level)
	}
	filter := fmt.Sprintf("%s  ·  %d 道题", group, len(m.rows))
	if m.query != "" {
		filter += "  ·  搜索 “" + m.query + "”"
	}
	cols := m.catalogColumns()
	normal, race := "普通", "竞态"
	if cols.status == 3 {
		normal, race = "普", "竞"
	}
	header := fit("  题号 / 题目", cols.title) + fit(normal, cols.status)
	if cols.race {
		header += race
	}
	lines := []string{m.catalogTitle(), m.paint(muted, filter), m.paint(accent, header)}
	if len(m.rows) == 0 {
		return append(lines, "没有匹配的题目。Esc 清除筛选。")
	}
	start := m.index / m.visible() * m.visible()
	for i := start; i < min(len(m.rows), start+m.visible()); i++ {
		lines = append(lines, m.catalogRow(i, cols))
	}
	return lines
}

func (m *ui) catalogTitle() string {
	title := m.paint(heading, "练习题库")
	if m.columns() < 45 || len(m.rows) == 0 {
		return title
	}
	passed := 0
	for _, l := range m.rows {
		if m.progress[l.ID][0] == "green" {
			passed++
		}
	}
	const cells = 10
	filled := cells * passed / len(m.rows)
	bar := m.paint(good, strings.Repeat("━", filled)) + m.paint(muted, strings.Repeat("─", cells-filled))
	progress := fmt.Sprintf("普通通过 %d/%d  ", passed, len(m.rows)) + bar
	return fit(title, m.columns()-ansi.StringWidth(progress)) + progress
}

func (m *ui) catalogRow(index int, cols catalogColumns) string {
	l := m.rows[index]
	title := lineText(l.ID + "  " + l.Title)
	cell := fit("  "+title, cols.title)
	if index == m.index {
		cell = m.paint(selected, fit("▸ "+title, cols.title))
	}
	pair := m.progress[l.ID]
	row := cell + m.catalogStatus(pair[0], cols.status)
	if cols.race {
		if l.SupportsRace() {
			row += m.catalogStatus(pair[1], cols.status)
		} else {
			row += m.paint(muted, "—")
		}
	}
	return row
}

func (m *ui) catalogStatus(state string, width int) string {
	i := outcome(state)
	label := i.symbol
	if width > 3 {
		label += " " + i.label
	}
	return m.paint(i.style, fit(label, width))
}

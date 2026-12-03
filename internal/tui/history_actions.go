package tui

import (
	"fmt"

	"concurrency.camp/internal/camp"
)

func (m *ui) restoreInitialAnswer() {
	result, err := camp.RestoreInitialAnswer(m.ctx, m.catalog.Root, *m.lesson)
	if err != nil {
		m.message = err.Error()
		return
	}
	status := "磁盘答案已是初始答案"
	if result.Changed {
		status = fmt.Sprintf("已恢复初始答案，记录 #%d", result.Revision.ID)
	}
	status += "　" + displayLocation(m.lessonLocation(m.lesson.AnswerFile()), m.cwd)
	if m.versions != nil {
		m.refreshHistory(status, 0)
		return
	}
	m.refresh()
	m.message = status
}

func (m *ui) restoreHistoryVersion(id int) {
	result, err := camp.RestoreAnswer(m.ctx, m.catalog.Root, *m.lesson, id)
	if err != nil {
		m.message = err.Error()
		return
	}
	path := displayLocation(m.lessonLocation(m.lesson.AnswerFile()), m.cwd)
	status := fmt.Sprintf("磁盘答案已与 #%d 相同　%s", id, path)
	if result.Changed {
		status = fmt.Sprintf("已从 #%d 恢复为 #%d　%s", id, result.Revision.ID, path)
	}
	if result.Revision.ID == id {
		m.refresh()
		m.message = status
		return
	}
	m.refreshHistory(status, 0)
}

func (m *ui) deleteHistoryVersion(id int) {
	if err := camp.DeleteRevision(m.ctx, m.catalog.Root, *m.lesson, id); err != nil {
		m.message = err.Error()
		return
	}
	m.refreshHistory(fmt.Sprintf("已删除记录 #%d", id), m.versions.index)
}

func (m *ui) refreshHistory(status string, selected int) {
	m.refresh()
	m.openAnswerHistory()
	if m.message != "" {
		m.message = status + "　" + m.message
		return
	}
	m.versions.index = max(0, min(selected, len(m.versions.rows)-1))
	m.message = status
}

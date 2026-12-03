package tui

import (
	"fmt"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/i18n"
)

func (m *ui) restoreInitialAnswer() {
	result, err := camp.RestoreInitialAnswer(m.ctx, m.catalog.Root, *m.lesson)
	if err != nil {
		m.message = err.Error()
		return
	}
	status := i18n.Text("history.restore.alreadyInitial")
	if result.Changed {
		status = fmt.Sprintf(i18n.Text("history.restore.initial"), result.Revision.ID)
	}
	status += "  " + displayLocation(m.lessonLocation(m.lesson.AnswerFile()), m.cwd)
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
	status := fmt.Sprintf(i18n.Text("history.restore.identical"), id, path)
	if result.Changed {
		status = fmt.Sprintf(i18n.Text("history.restore.success"), id, result.Revision.ID, path)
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
	m.refreshHistory(fmt.Sprintf(i18n.Text("history.delete.success"), id), m.versions.index)
}

func (m *ui) refreshHistory(status string, selected int) {
	m.refresh()
	m.openAnswerHistory()
	if m.message != "" {
		m.message = status + "  " + m.message
		return
	}
	m.versions.index = max(0, min(selected, len(m.versions.rows)-1))
	m.message = status
}

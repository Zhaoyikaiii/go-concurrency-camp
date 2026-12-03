package tui

import (
	"fmt"
	"strings"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/i18n"
)

func (m *ui) mentorView() ([]string, string) {
	lines := []string{camp.Plain(m.lesson.ID + "  " + m.lesson.Title + i18n.Text("tutor.page.breadcrumb"))}
	prompt := m.mentorPromptLines()
	start := min(m.mentor.scroll, max(0, len(prompt)-m.visible()))
	lines = append(lines, prompt[start:min(len(prompt), start+m.visible())]...)
	keys := []string{i18n.Text("tutor.keys.copy"), i18n.Text("tutor.keys.edit")}
	if m.ide.Agent != nil || m.ide.MentorEditor != nil || len(m.ide.Choices) > 0 {
		keys = append([]string{i18n.Text("tutor.keys.open")}, keys...)
	}
	if m.apiTutor {
		keys = append(keys, i18n.Text("tutor.keys.send"))
	}
	keys = append(keys, i18n.Text("navigation.scroll"), i18n.Text("navigation.back"))
	return lines, strings.Join(keys, "  ")
}

func (m *ui) mentorTarget() string {
	if len(m.ide.Choices) > 0 {
		return i18n.Text("config.editor.chooseMentor")
	}
	target := m.ide.EditorName
	if target == "" && m.ide.Agent == nil {
		if m.ide.Source != "" {
			return fmt.Sprintf(i18n.Text("tutor.editor.invalid"), m.ide.Source)
		}
		return i18n.Text("tutor.editor.missing")
	}
	if m.ide.Source != "" {
		target += fmt.Sprintf(i18n.Text("tutor.editor.source"), m.ide.Source)
	}
	if m.ide.Agent != nil {
		return target + fmt.Sprintf(i18n.Text("tutor.editor.draft"), m.ide.Agent.Name())
	}
	return target + i18n.Text("tutor.editor.answer")
}

func (m *ui) mentorPromptLines() []string {
	target := m.mentorTarget()
	if m.link != nil && m.link.current.ID != 0 {
		target += fmt.Sprintf(i18n.Text("tutor.mcp.request"), m.link.current.ID, m.link.session)
	}
	return m.wrap(target + i18n.Text("tutor.prompt.heading") + m.mentor.draft.Prompt())
}

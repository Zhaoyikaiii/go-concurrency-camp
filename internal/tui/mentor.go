package tui

import (
	"context"
	"fmt"
	"io"
	"strings"

	"concurrency.camp/internal/clipboard"
	"concurrency.camp/internal/i18n"
	"concurrency.camp/internal/ide"
	"concurrency.camp/internal/tutor"
	tea "github.com/charmbracelet/bubbletea"
)

func defaultQuestion() string {
	return i18n.Text("tutor.question.default")
}

type mentorPage struct {
	draft  ide.Draft
	scroll int
}

type mentorDone struct {
	status string
	err    error
}

func (m *ui) openMentor() bool {
	question := defaultQuestion()
	if m.link != nil && m.link.current.LessonID == m.lesson.ID {
		question = m.link.current.Question
	}
	draft, err := tutor.PrepareDraft(m.ctx, m.catalog.Root, *m.lesson, question)
	if err != nil {
		m.message = err.Error()
		return false
	}
	m.mentor = &mentorPage{draft: draft}
	m.message = ""
	m.refreshEditor()
	return true
}

func (m *ui) setMentorQuestion(question string) {
	question = strings.TrimSpace(question)
	if question == "" {
		question = defaultQuestion()
	}
	if m.publishQuestion(question) {
		m.mentor.draft.Question = question
		m.mentor.scroll = 0
		m.message = ""
	}
}

func (m *ui) mentorKey(key string) tea.Cmd {
	p := m.mentor
	switch key {
	case "esc", "b":
		m.mentor, m.message = nil, ""
	case "a":
		return m.withEditor(m.openMentorIDE)
	case "c":
		return m.copyMentorPrompt()
	case "e":
		m.editing, m.input, m.message = "question", p.draft.Question, ""
		if m.input == defaultQuestion() {
			m.input = ""
		}
	case "enter":
		if m.apiTutor {
			return m.ask(p.draft.Question)
		}
	case "up", "down", "k", "j", "pgup", "pgdown", "home", "end":
		limit := max(0, len(m.mentorPromptLines())-m.visible())
		p.scroll = moveInPanel(key, p.scroll, limit, m.visible())
	}
	return nil
}

func (m *ui) copyMentorPrompt() tea.Cmd {
	prompt, write := m.mentor.draft.Prompt(), m.copyPrompt
	return m.mentorAction(i18n.Text("tutor.action.copying"), func(ctx context.Context) (string, error) {
		return write(ctx, prompt)
	})
}

func (m *ui) openMentorIDE() tea.Cmd {
	if agent := m.ide.Agent; agent != nil {
		draft := m.mentor.draft
		return m.mentorAction(fmt.Sprintf(i18n.Text("tutor.action.opening"), agent.Name()), func(ctx context.Context) (string, error) {
			return fmt.Sprintf(i18n.Text("tutor.draft.opened"), agent.Name()), agent.OpenDraft(ctx, draft)
		})
	}
	if m.ide.MentorEditor == nil {
		m.message = m.mentorTarget()
		return nil
	}
	return m.openAnswer(m.ide.MentorEditor, m.lessonLocation(m.lesson.AnswerFile()))
}

func (m *ui) mentorAction(label string, action func(context.Context) (string, error)) tea.Cmd {
	ctx, cancel := context.WithCancel(m.ctx)
	m.busy, m.cancel, m.message = label, cancel, ""
	return func() tea.Msg {
		defer cancel()
		status, err := action(ctx)
		return mentorDone{status, err}
	}
}

func clipboardWriter(out io.Writer) func(context.Context, string) (string, error) {
	return func(ctx context.Context, prompt string) (string, error) {
		if clipboard.Remote() && out != nil {
			return i18n.Text("tutor.clipboard.terminal"), clipboard.WriteTerminal(out, prompt)
		}
		return i18n.Text("tutor.clipboard.copied"), clipboard.Write(ctx, prompt)
	}
}

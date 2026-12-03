package tui

import (
	"context"
	"io"
	"strings"

	"concurrency.camp/internal/clipboard"
	"concurrency.camp/internal/ide"
	"concurrency.camp/internal/tutor"
	tea "github.com/charmbracelet/bubbletea"
)

const defaultQuestion = "根据现在的测试，给我一个下一步可以验证的问题。"

type mentorPage struct {
	draft  ide.Draft
	scroll int
}

type mentorDone struct {
	status string
	err    error
}

func (m *ui) openMentor() bool {
	draft, err := tutor.PrepareDraft(m.ctx, m.catalog.Root, *m.lesson, defaultQuestion)
	if err != nil {
		m.message = err.Error()
		return false
	}
	m.mentor = &mentorPage{draft: draft}
	m.message = ""
	return true
}

func (p *mentorPage) setQuestion(question string) {
	question = strings.TrimSpace(question)
	if question == "" {
		question = defaultQuestion
	}
	p.draft.Question = question
	p.scroll = 0
}

func (m *ui) mentorKey(key string) tea.Cmd {
	p := m.mentor
	switch key {
	case "esc", "b":
		m.mentor, m.message = nil, ""
	case "a":
		return m.openMentorIDE()
	case "c":
		return m.copyMentorPrompt()
	case "e":
		m.editing, m.input, m.message = "question", p.draft.Question, ""
		if m.input == defaultQuestion {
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
	return m.mentorAction("正在复制提示词", func(ctx context.Context) (string, error) {
		return write(ctx, prompt)
	})
}

func (m *ui) openMentorIDE() tea.Cmd {
	if agent := m.ide.Agent; agent != nil {
		draft := m.mentor.draft
		return m.mentorAction("正在打开 "+agent.Name(), func(ctx context.Context) (string, error) {
			return "已请求新建 " + agent.Name() + " 草稿，请在面板中检查并发送", agent.OpenDraft(ctx, draft)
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
			return "已请求本地终端复制提示词", clipboard.WriteTerminal(out, prompt)
		}
		return "已复制提示词", clipboard.Write(ctx, prompt)
	}
}

package tui

import (
	"context"
	"fmt"
	"strings"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/ide"
	"concurrency.camp/internal/tutor"
	tea "github.com/charmbracelet/bubbletea"
)

func (m *ui) checkpoint() {
	revision, err := camp.SaveAnswer(m.ctx, m.catalog.Root, *m.lesson)
	if err != nil {
		m.message = err.Error()
		return
	}
	m.refresh()
	m.message = fmt.Sprintf("已保存答案 #%d，按 l 查看历史", revision.ID)
}

func (m *ui) finishRun(done runDone) {
	m.busy, m.cancel = "", nil
	m.refresh()
	if done.err != nil {
		m.message = done.err.Error()
		return
	}
	m.selectResult(done.result)
	m.message = "测试完成 · " + camp.Label(done.result)
}

func (m *ui) receiveReply(done replyDone) {
	m.busy, m.cancel = "", nil
	if done.err != nil {
		m.message = done.err.Error()
		return
	}
	id := m.lesson.ID
	h := append(m.history[id], tutor.Message{Role: "user", Content: done.question}, tutor.Message{Role: "assistant", Content: done.answer})
	m.history[id] = h[max(0, len(h)-12):]
	m.scroll = m.chatStart()
	m.message = "可按 a 继续追问"
}

func (m *ui) afterEditor(done editDone) tea.Cmd {
	if m.lesson == nil {
		return nil
	}
	if done.id == m.lesson.ID {
		m.refresh()
		m.message = "编辑器保存后，按 s 记录答案或 t 验题"
		if m.versions != nil {
			m.message = "若 IDE 仍显示旧内容，请从磁盘重新加载工作文件"
		}
		if done.err != nil {
			m.message = done.err.Error()
		}
	}
	// tea.Exec releases the terminal and resets mouse reporting.
	return tea.EnableMouseCellMotion
}

func (m *ui) run(race bool) tea.Cmd {
	ctx, cancel := context.WithCancel(m.ctx)
	m.cancel = cancel
	m.busy = "正在验题"
	if race {
		m.busy = "正在进行竞态检测"
	}
	m.tab = 1
	m.scroll = 0
	m.message = ""
	l := *m.lesson
	root := m.catalog.Root
	return func() tea.Msg {
		defer cancel()
		result, err := camp.Run(ctx, root, l, race)
		return runDone{result, err}
	}
}

func (m *ui) ask(question string) tea.Cmd {
	if strings.TrimSpace(question) == "" {
		question = "根据现在的测试，给我一个下一步可以验证的问题。"
	}
	if !m.apiTutor {
		return m.openAgentDraft(question)
	}
	client, err := tutor.FromEnv()
	if err != nil {
		m.message = err.Error()
		return nil
	}
	m.refresh()
	ctx, cancel := context.WithCancel(m.ctx)
	m.cancel = cancel
	m.busy = "导师正在回答"
	l, last, level := *m.lesson, m.last, max(1, m.hints[m.lesson.ID])
	root := m.catalog.Root
	history := append([]tutor.Message(nil), m.history[l.ID]...)
	return func() tea.Msg {
		defer cancel()
		a, e := client.Guide(ctx, root, l, last, level, question, history)
		return replyDone{question, a, e}
	}
}

func (m *ui) openAgentDraft(question string) tea.Cmd {
	ctx, cancel := context.WithCancel(m.ctx)
	m.cancel = cancel
	m.busy = "正在打开 " + m.ide.Agent.Name()
	root, lesson, agent := m.catalog.Root, *m.lesson, m.ide.Agent
	return func() tea.Msg {
		defer cancel()
		err := tutor.OpenDraft(ctx, agent, root, lesson, question)
		return agentDraftDone{err}
	}
}
func (m *ui) openLocation(loc ide.Location) tea.Cmd {
	if loc.Path == "" {
		m.message = "当前测试记录没有可跳转的本题行号"
		return nil
	}
	m.message = ""
	if loc.Path != camp.AnswerPath(m.catalog.Root, *m.lesson) {
		m.readLessonFile(loc)
		return nil
	}
	_, err := camp.EnsureAnswer(m.ctx, m.catalog.Root, *m.lesson)
	if err != nil {
		m.message = err.Error()
		return nil
	}
	cmd, err := m.ide.Editor.OpenFile(m.ctx, loc)
	if err != nil {
		m.message = err.Error()
		return nil
	}
	id := m.lesson.ID
	return tea.Exec(cmd, func(e error) tea.Msg { return editDone{id, e} })
}

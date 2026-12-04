package tui

import (
	"context"
	"errors"
	"fmt"
	"io"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/clipboard"
	"concurrency.camp/internal/i18n"
	"concurrency.camp/internal/ide"
	"concurrency.camp/internal/tutor"
	tea "github.com/charmbracelet/bubbletea"
)

func (m *ui) startAction(label string, action func(context.Context) (string, error)) tea.Cmd {
	ctx, cancel := context.WithCancel(m.ctx)
	m.busy, m.cancel, m.message = label, cancel, ""
	return func() tea.Msg {
		defer cancel()
		status, err := action(ctx)
		return actionDone{status, err}
	}
}

func clipboardWriter(out io.Writer) func(context.Context, string) (string, error) {
	return func(ctx context.Context, text string) (string, error) {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if clipboard.Remote() && out != nil {
			return i18n.Text("clipboard.terminal"), clipboard.WriteTerminal(out, text)
		}
		return i18n.Text("clipboard.copied"), clipboard.Write(ctx, text)
	}
}

func (m *ui) copyTestContext() tea.Cmd {
	result := m.last
	if result.At.IsZero() && result.State != "blocked" {
		m.message = i18n.Text("test.copy.empty")
		return nil
	}
	report, write := m.testContext(), m.copyText
	return m.startAction(i18n.Text("test.copy.progress"), func(ctx context.Context) (string, error) {
		return write(ctx, report)
	})
}

func (m *ui) checkpoint() {
	revision, err := camp.SaveAnswer(m.ctx, m.catalog.Root, *m.lesson)
	if err != nil {
		m.message = err.Error()
		return
	}
	m.refresh()
	m.message = fmt.Sprintf(i18n.Text("history.save.success"), revision.ID)
}

func (m *ui) finishRun(done runDone) {
	race := m.activity != nil && m.activity.race
	m.activity = nil
	m.busy, m.cancel = "", nil
	m.refresh()
	if errors.Is(done.err, context.Canceled) {
		m.selectMode(race)
		m.message = i18n.Text("test.canceled")
		return
	}
	if done.err != nil {
		result := done.result
		if result.State == "" {
			result = camp.Result{State: "blocked", Race: race, Output: done.err.Error()}
		}
		m.selectResult(result)
		m.message = done.err.Error()
		return
	}
	m.selectResult(done.result)
	m.message = i18n.Text("test.completed") + camp.Label(done.result)
}

func (m *ui) receiveReply(done replyDone) {
	m.busy, m.cancel = "", nil
	if done.err != nil {
		m.message = done.err.Error()
		return
	}
	id := m.lesson.ID
	if m.link != nil {
		if err := m.link.store.Reply(m.ctx, done.requestID, done.answer); err != nil {
			m.message = err.Error()
			return
		}
		turns, err := m.link.store.Conversation(m.ctx, m.link.session, id, 6)
		if err != nil {
			m.message = err.Error()
			return
		}
		m.link.notified = done.requestID
		m.setMentorHistory(id, turns)
	} else {
		h := append(m.history[id], tutor.Message{Role: "user", Content: done.question}, tutor.Message{Role: "assistant", Content: done.answer})
		m.history[id] = h[max(0, len(h)-12):]
	}
	m.mentor = nil
	m.tab = 2
	m.scroll = m.chatStart()
	m.message = i18n.Text("tutor.followUp")
}

func (m *ui) afterEditor(done editDone) tea.Cmd {
	if m.lesson == nil {
		return nil
	}
	if done.id == m.lesson.ID {
		m.refresh()
		m.message = i18n.Text("lesson.edit.returned")
		if m.mentor != nil {
			m.message = fmt.Sprintf(i18n.Text("tutor.editor.opened"), m.ide.EditorName)
		}
		if m.versions != nil {
			m.message = i18n.Text("history.restore.reload")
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
	m.busy = i18n.Text("test.running.standard")
	if race {
		m.busy = i18n.Text("test.running.race")
	}
	m.tab = 1
	m.scroll = 0
	m.message = ""
	l := *m.lesson
	root := m.catalog.Root
	m.activity = newTestActivity(race)
	check := func() tea.Msg {
		defer cancel()
		result, err := camp.Run(ctx, root, l, race)
		return runDone{result, err}
	}
	return tea.Batch(check, m.activity.tick())
}

func (m *ui) ask(question string) tea.Cmd {
	client, err := tutor.FromEnv()
	if err != nil {
		m.message = err.Error()
		return nil
	}
	var requestID int
	if m.link != nil {
		turn := m.link.current
		if turn.ID != 0 {
			turn, err = m.link.store.Turn(m.ctx, turn.ID)
			if err != nil {
				m.message = err.Error()
				return nil
			}
		}
		if turn.ID == 0 || turn.LessonID != m.lesson.ID || turn.Question != question || turn.Reply != "" {
			if !m.publishQuestion(question) {
				return nil
			}
		}
		requestID = m.link.current.ID
	}
	m.refresh()
	ctx, cancel := context.WithCancel(m.ctx)
	m.cancel = cancel
	m.busy = i18n.Text("tutor.waiting")
	l, last, level := *m.lesson, m.last, max(1, m.hints[m.lesson.ID])
	root := m.catalog.Root
	history := append([]tutor.Message(nil), m.history[l.ID]...)
	return func() tea.Msg {
		defer cancel()
		a, e := client.Guide(ctx, root, l, last, level, question, history)
		return replyDone{requestID: requestID, question: question, answer: a, err: e}
	}
}

func (m *ui) openLocation(loc ide.Location) tea.Cmd {
	if loc.Path == "" {
		m.message = i18n.Text("test.location.missing")
		return nil
	}
	m.message = ""
	if loc.Path != camp.AnswerPath(m.catalog.Root, *m.lesson) {
		m.readLessonFile(loc)
		return nil
	}
	return m.openAnswer(m.ide.Editor, loc)
}

func (m *ui) openAnswer(editor ide.FileOpener, loc ide.Location) tea.Cmd {
	_, err := camp.EnsureAnswer(m.ctx, m.catalog.Root, *m.lesson)
	if err != nil {
		m.message = err.Error()
		return nil
	}
	cmd, err := editor.OpenFile(m.ctx, loc)
	if err != nil {
		m.message = err.Error()
		return nil
	}
	id := m.lesson.ID
	return tea.Exec(cmd, func(e error) tea.Msg { return editDone{id, e} })
}

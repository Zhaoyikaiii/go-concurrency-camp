package tui

import (
	"context"
	"crypto/rand"
	"fmt"
	"time"

	"concurrency.camp/internal/history"
	"concurrency.camp/internal/i18n"
	"concurrency.camp/internal/tutor"
	tea "github.com/charmbracelet/bubbletea"
)

type mentorLink struct {
	store    *history.MentorStore
	session  string
	current  history.MentorTurn
	notified int
}

func (m *ui) connectMentor() (func(), error) {
	store, err := history.OpenMentor(m.ctx, m.catalog.Root, history.ReadWriteCreate)
	if err != nil {
		return nil, err
	}
	link := &mentorLink{store: store, session: rand.Text()}
	m.link = link
	ctx, cancel := context.WithCancel(m.ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(history.MentorHeartbeat)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				_ = store.Heartbeat(ctx, link.session)
			}
		}
	}()
	return func() {
		cancel()
		<-done
		cleanup, stop := context.WithTimeout(context.Background(), 2*time.Second)
		defer stop()
		_ = store.EndSession(cleanup, link.session)
		store.Close()
	}, nil
}

func (m *ui) publishQuestion(question string) bool {
	if m.link == nil {
		return true
	}
	turn, err := m.link.store.Focus(m.ctx, m.link.session, m.lesson.ID, question, i18n.Current(), m.hints[m.lesson.ID])
	if err != nil {
		m.message = err.Error()
		return false
	}
	m.link.current = turn
	return true
}

func (m *ui) leaveMentorLesson() {
	if m.link != nil {
		if err := m.link.store.Leave(m.ctx, m.link.session); err != nil {
			m.message = err.Error()
		}
		m.link.current = history.MentorTurn{}
	}
}

type mentorInbox struct {
	lessonID           string
	notifiedBeforePoll int
	turns              []history.MentorTurn
	err                error
}

func (m *ui) pollMentor() tea.Cmd {
	if m.link == nil {
		return nil
	}
	var lessonID string
	if m.lesson != nil {
		lessonID = m.lesson.ID
	}
	store, session, ctx := m.link.store, m.link.session, m.ctx
	notified := m.link.notified
	return tea.Tick(time.Second, func(time.Time) tea.Msg {
		inbox := mentorInbox{lessonID: lessonID, notifiedBeforePoll: notified}
		if lessonID != "" {
			inbox.turns, inbox.err = store.Conversation(ctx, session, lessonID, 6)
		}
		return inbox
	})
}

func (m *ui) receiveMentorInbox(inbox mentorInbox) {
	if m.lesson == nil || m.lesson.ID != inbox.lessonID || m.link == nil {
		return
	}
	// A direct API reply may already have refreshed the history since this poll started.
	if inbox.notifiedBeforePoll != m.link.notified {
		return
	}
	if inbox.err != nil {
		m.message = inbox.err.Error()
		return
	}
	m.setMentorHistory(inbox.lessonID, inbox.turns)
	turn := m.link.current
	if turn.Reply == "" || m.link.notified == turn.ID || m.editing != "" || m.busy != "" {
		return
	}
	m.link.notified = turn.ID
	m.message = fmt.Sprintf(i18n.Text("tutor.mcp.received"), turn.ID)
	if m.mentor != nil {
		m.mentor, m.tab = nil, 2
	}
	if m.tab == 2 {
		m.scroll = m.chatStart()
	}
}

func (m *ui) setMentorHistory(lessonID string, turns []history.MentorTurn) {
	var messages []tutor.Message
	for _, turn := range turns {
		messages = append(messages, tutor.Message{Role: "user", Content: turn.Question}, tutor.Message{Role: "assistant", Content: turn.Reply})
		if turn.ID == m.link.current.ID {
			m.link.current.Reply = turn.Reply
		}
	}
	m.history[lessonID] = messages
}
